package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/providers"
	"lyra/internal/rules"
)

type providerTestPayload struct {
	Provider string `json:"provider"`
	Mode     string `json:"mode"`
	Fixture  string `json:"fixture"`
	Section  string `json:"section"`
}

func (w *Worker) jobProviderTest(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p providerTestPayload
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid provider_test payload: %w", err)
	}
	if p.Mode == "" {
		p.Mode = "fixture"
	}
	if p.Mode != "fixture" && p.Mode != "live" {
		return jobResult{}, fmt.Errorf("invalid_mode")
	}
	if p.Provider == "" {
		return jobResult{}, fmt.Errorf("provider_required")
	}
	runID, err := w.Store.CreateRun(ctx, "provider_test", int64(w.Cfg.Limits.RequestsPerRun))
	if err != nil {
		return jobResult{}, err
	}
	run := catalog.Run{ID: runID, Trigger: "provider_test", Budget: int64(w.Cfg.Limits.RequestsPerRun)}
	limiter := providers.NewLimiter(w.Cfg.Limits.GlobalRPS)
	budget := providers.NewBudget(w.Cfg.Limits.RequestsPerRun)
	rts, bad := w.loadProviders(ctx, limiter, budget)
	var rt *providerRuntime
	for _, r := range rts {
		if r.rule.ID == p.Provider {
			rt = r
			break
		}
	}
	if rt == nil {
		run.Errors++
		run.ExitState = "rule_error"
		if e, ok := bad[p.Provider]; ok {
			run.Detail = e.Err.Error()
		} else {
			run.Detail = "source not found or disabled"
		}
		_ = w.Store.FinishRun(ctx, run)
		return jobResult{}, fmt.Errorf("rule_error: %s", run.Detail)
	}
	if p.Mode == "fixture" {
		results, err := w.runFixtureTests(ctx, rt, p)
		if err != nil {
			run.Errors++
			run.ExitState = "failed"
			run.Detail = err.Error()
			_ = w.Store.FinishRun(ctx, run)
			return jobResult{}, err
		}
		failed := 0
		for _, r := range results {
			if !r.Passed {
				failed++
				run.Errors++
			}
		}
		run.Detail = fmt.Sprintf("fixture tests: %d/%d passed", len(results)-failed, len(results))
		if failed > 0 {
			run.ExitState = "partial"
		} else {
			run.ExitState = "ok"
		}
		_ = w.Store.FinishRun(ctx, run)
		res := map[string]any{"mode": "fixture", "tests": results}
		if failed > 0 {
			return jobResult{Result: res}, fmt.Errorf("fixture_failed")
		}
		return jobResult{Result: res}, nil
	}
	// Live mode never writes. It needs an explicit sample in the rule's tests
	// block; the server does not invent a song title/artist.
	results, err := w.runLiveTests(ctx, rt, p)
	run.Requests = rt.client.Snapshot().Requests
	w.persistHealth(ctx, rt)
	if err != nil {
		run.Errors++
		run.ExitState = "failed"
		run.Detail = err.Error()
		_ = w.Store.FinishRun(ctx, run)
		return jobResult{}, err
	}
	failed := 0
	for _, r := range results {
		if !r.Passed {
			failed++
			run.Errors++
		}
	}
	run.Detail = fmt.Sprintf("live tests: %d/%d passed", len(results)-failed, len(results))
	if failed > 0 {
		run.ExitState = "partial"
	} else {
		run.ExitState = "ok"
	}
	_ = w.Store.FinishRun(ctx, run)
	res := map[string]any{"mode": "live", "tests": results}
	if failed > 0 {
		return jobResult{Result: res}, fmt.Errorf("live_test_failed")
	}
	return jobResult{Result: res}, nil
}

func (w *Worker) runFixtureTests(ctx context.Context, rt *providerRuntime, p providerTestPayload) ([]rules.TestResult, error) {
	if p.Fixture != "" {
		res := rt.rule.RunTestWithFixture(ctx, p.Section, p.Fixture)
		return []rules.TestResult{res}, nil
	}
	if len(rt.rule.Tests) == 0 {
		return nil, fmt.Errorf("no_fixture_tests_declared")
	}
	var out []rules.TestResult
	for _, t := range rt.rule.Tests {
		out = append(out, rt.rule.RunTest(ctx, t))
	}
	return out, nil
}

func (w *Worker) runLiveTests(ctx context.Context, rt *providerRuntime, p providerTestPayload) ([]rules.TestResult, error) {
	// Only declared tests with a search input are live-safe: they carry an
	// explicit artist/title sample. Detail/lyrics live tests are not offered
	// because their candidate seed could silently be stale.
	var tests []rules.RuleTest
	for _, t := range rt.rule.Tests {
		if t.Section == "search" && len(t.Input) > 0 {
			tests = append(tests, t)
		}
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf("no_live_test_input")
	}
	var out []rules.TestResult
	for _, t := range tests {
		res := rules.TestResult{Name: t.Name, Section: t.Section}
		in := providers.SearchInput{}
		if v, ok := t.Input["title"]; ok {
			in.Title, _ = v.(string)
		}
		if v, ok := t.Input["artist"]; ok {
			in.Artist, _ = v.(string)
		}
		cands, _, err := rt.engine.Search(ctx, in)
		if err != nil {
			res.ErrorClass = string(classifyProviderError(rt.client, err))
			res.Error = err.Error()
		} else {
			res.Passed = true
			res.Candidates = len(cands)
			if t.ExpectCandidates != nil && *t.ExpectCandidates != len(cands) {
				res.Passed = false
				res.Error = fmt.Sprintf("expected %d candidates, got %d", *t.ExpectCandidates, len(cands))
			}
		}
		out = append(out, res)
	}
	return out, nil
}

var _ = time.Second
