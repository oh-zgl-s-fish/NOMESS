package worker

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/priority"
	"lyra/internal/providers"
	"lyra/internal/rules"
)

type providerRuntime struct {
	rule   *rules.Rule
	client *providers.HTTPClient
	engine *rules.Engine
}

func (w *Worker) loadProviders(ctx context.Context, limiter *providers.Limiter, budget *providers.Budget) ([]*providerRuntime, map[string]rules.RuleError) {
	rs, errs := rules.LoadAll(w.Cfg.Rules.Dir, w.Cfg.Rules.SecretsFile)
	valid := map[string]bool{}
	var out []*providerRuntime
	for _, r := range rs {
		valid[r.ID] = true
		existing, _ := w.Store.GetProviderHealth(ctx, r.ID)
		sameRule := existing.Provider != "" && existing.RuleSHA == r.SHA
		h := catalog.ProviderHealth{Provider: r.ID, Enabled: r.Enabled, RuleSHA: r.SHA, RulePath: r.Path,
			Status: "disabled", LastRunNS: time.Now().UnixNano()}
		if sameRule {
			h.Requests, h.Errors, h.SchemaErrors = existing.Requests, existing.Errors, existing.SchemaErrors
			h.LastOKNS, h.LastError = existing.LastOKNS, existing.LastError
			h.ConsecutiveFailures, h.BreakerUntilNS = existing.ConsecutiveFailures, existing.BreakerUntilNS
		}
		if !r.Enabled {
			_ = w.Store.UpsertProvider(ctx, h)
			continue
		}
		opt := providerOptions(w, r, limiter, budget)
		if sameRule {
			opt.InitialRequests, opt.InitialErrors, opt.InitialSchema = int(existing.Requests), int(existing.Errors), int(existing.SchemaErrors)
			opt.InitialLastOKNS, opt.InitialLastError = existing.LastOKNS, existing.LastError
			opt.InitialConsecutive, opt.InitialBreakerUntilNS = int(existing.ConsecutiveFailures), existing.BreakerUntilNS
		}
		rt, err := w.newRuntimeWithOptions(r, opt)
		if err != nil {
			h.Status = "rule_error"
			h.LastError = err.Error()
			_ = w.Store.UpsertProvider(ctx, h)
			continue
		}
		// Carry state through in the table; the next persist will replace these
		// counters with the post-request snapshot.
		h.Status = "ok"
		if sameRule && existing.Status == "degraded" {
			h.Status = "degraded"
		}
		_ = w.Store.UpsertProvider(ctx, h)
		out = append(out, rt)
	}
	bad := map[string]rules.RuleError{}
	for _, e := range errs {
		bad[e.ID] = e
		if e.ID == "" || valid[e.ID] {
			continue
		}
		_ = w.Store.UpsertProvider(ctx, catalog.ProviderHealth{
			Provider: e.ID, Enabled: true, RulePath: e.Path, Status: "rule_error",
			LastError: e.Err.Error(), LastRunNS: time.Now().UnixNano(),
		})
	}
	return out, bad
}

func (w *Worker) newRuntime(r *rules.Rule, limiter *providers.Limiter, budget *providers.Budget) (*providerRuntime, error) {
	return w.newRuntimeWithOptions(r, providerOptions(w, r, limiter, budget))
}

func providerOptions(w *Worker, r *rules.Rule, limiter *providers.Limiter, budget *providers.Budget) providers.Options {
	headers := http.Header{}
	for k, v := range r.Headers {
		v = strings.ReplaceAll(v, "{{ sources.user_agent }}", w.Cfg.Sources.UserAgent)
		headers.Set(k, v)
	}
	return providers.Options{
		Provider: r.ID, RuleSHA: r.SHA, RulePath: r.Path, AllowedHosts: r.AllowedHosts,
		Headers: headers, Cookie: r.Cookie, ProxyURL: r.Proxy, RatePerSec: r.RatePerSec,
		GlobalLimiter: limiter, JSONMaxBytes: w.Cfg.Limits.JSONMaxBytes, AssetMaxBytes: w.Cfg.Limits.AssetMaxBytes,
		DefaultTimeout: 15 * time.Second, Budget: budget, Store: w.Store, CacheDir: w.Cfg.CacheDir(),
		CacheMaxBytes: int64(w.Cfg.Limits.CacheMaxMB) << 20, BreakerFailures: 5, BreakerCooldown: 15 * time.Minute,
		Enabled: r.Enabled,
	}
}

func (w *Worker) newRuntimeWithOptions(r *rules.Rule, opt providers.Options) (*providerRuntime, error) {
	c, err := providers.NewHTTPClient(opt)
	if err != nil {
		return nil, err
	}
	return &providerRuntime{rule: r, client: c, engine: rules.NewEngine(r, c)}, nil
}

func (w *Worker) persistHealth(ctx context.Context, rt *providerRuntime) {
	h := rt.client.Snapshot()
	h.RulePath = rt.rule.Path
	if !rt.rule.Enabled {
		h.Status = "disabled"
	}
	_ = w.Store.UpsertProvider(ctx, h)
}

func (w *Worker) orderRuntimesFor(rt []*providerRuntime, prio priority.Resolved, kind string, cjk bool) []*providerRuntime {
	byID := map[string]*providerRuntime{}
	for _, r := range rt {
		byID[r.rule.ID] = r
	}
	var out []*providerRuntime
	for _, id := range prio.Order(kind, cjk) {
		if r := byID[id]; r != nil {
			out = append(out, r)
		}
	}
	return out
}

// classifyProviderError updates the client's API-level classification and
// returns the class. Transport/HTTP failures were already recorded in Do.
func classifyProviderError(client *providers.HTTPClient, err error) providers.ErrorClass {
	var pe *providers.Error
	if errors.As(err, &pe) {
		if pe.Class != providers.ClassBlocked && pe.Class != providers.ClassNotAllowed && pe.Class != providers.ClassNetwork && pe.Class != providers.ClassRateLimit {
			client.RecordFailure(pe.Class)
		}
		return pe.Class
	}
	client.RecordFailure(providers.ClassNetwork)
	return providers.ClassNetwork
}
