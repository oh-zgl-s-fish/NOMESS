package worker

import (
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"lyra/internal/acoustid"
	"lyra/internal/match"
	"lyra/internal/providers"
)

// newAcoustIDClient builds the optional fingerprint stage for one scrape job.
// It is nil when disabled or not configured; no fpcalc/API call happens then.
func (w *Worker) newAcoustIDClient(limiter *providers.Limiter, budget *providers.Budget) (*acoustid.Client, *providers.HTTPClient) {
	a := w.Cfg.AcoustID
	if !a.Enabled || strings.TrimSpace(a.APIKeyFile) == "" || strings.TrimSpace(a.FPCalcPath) == "" {
		return nil, nil
	}
	appKey, err := acoustid.ReadKeyFile(a.APIKeyFile)
	if err != nil {
		return nil, nil
	}
	if st, err := os.Stat(a.FPCalcPath); err != nil || st.IsDir() {
		return nil, nil
	}
	userKey, _ := acoustid.ReadKeyFile(a.UserKeyFile) // optional before 2027
	hc, err := providers.NewHTTPClient(providers.Options{
		Provider: "acoustid", AllowedHosts: []string{"api.acoustid.org"},
		RatePerSec: 1, GlobalLimiter: limiter, Budget: budget,
		JSONMaxBytes: w.Cfg.Limits.JSONMaxBytes, AssetMaxBytes: w.Cfg.Limits.AssetMaxBytes,
		DefaultTimeout: 15 * time.Second, Enabled: true,
	})
	if err != nil {
		return nil, nil
	}
	return &acoustid.Client{
		Doer:   hc,
		Runner: acoustid.FPCalc{Path: a.FPCalcPath, Timeout: 30 * time.Second},
		Opt: acoustid.Options{AppKey: appKey, UserKey: userKey, UserAgent: w.Cfg.Sources.UserAgent,
			MinScore: a.MinScore, Timeout: 15 * time.Second},
	}, hc
}

// applyAcoustIDLocal fills only missing local identity fields from a
// fingerprint result. Existing embedded fields must agree with AcoustID, and
// the duration must be within the configured tolerance; otherwise the
// fingerprint is ignored and the normal (review-worthy) path continues. The
// result is evidence, not a write decision; the tags chain still applies its
// own gates and is the only writer.
func applyAcoustIDLocal(local *match.Local, results []acoustid.Result, toleranceMS int64) bool {
	for _, r := range results {
		if strings.TrimSpace(r.Title) == "" || len(r.Artists) == 0 {
			continue
		}
		if local.DurationMS > 0 && r.DurationMS > 0 && abs64(local.DurationMS-r.DurationMS) > toleranceMS {
			continue
		}
		if local.Title != "" && match.Normalize(local.Title) != match.Normalize(r.Title) {
			continue
		}
		if len(local.Artists) > 0 && !sameArtists(local.Artists, r.Artists) {
			continue
		}
		changed := false
		if local.Title == "" {
			local.Title = r.Title
			changed = true
		}
		if len(local.Artists) == 0 {
			local.Artists = append([]string(nil), r.Artists...)
			changed = true
		}
		if local.Album == "" && strings.TrimSpace(r.Album) != "" {
			local.Album = r.Album
			changed = true
		}
		if local.DurationMS == 0 && r.DurationMS > 0 {
			local.DurationMS = r.DurationMS
			changed = true
		}
		if changed {
			return true
		}
	}
	return false
}

func sameArtists(a, b []string) bool {
	set := func(in []string) []string {
		seen := map[string]bool{}
		var out []string
		for _, s := range in {
			n := match.Normalize(s)
			if n == "" || seen[n] {
				continue
			}
			seen[n] = true
			out = append(out, n)
		}
		sort.Strings(out)
		return out
	}
	as, bs := set(a), set(b)
	if len(as) != len(bs) {
		return false
	}
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

func abs64(v int64) int64 {
	return int64(math.Abs(float64(v)))
}
