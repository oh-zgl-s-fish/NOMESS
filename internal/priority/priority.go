// Package priority resolves the editable source order for tags/cover/lyrics.
// A validated JSON override under data_dir is the single effective truth;
// config.toml [source_priority] is the initial value and fallback.
package priority

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"lyra/internal/config"
	"lyra/internal/rules"
)

const FileName = "source_priority.json"

type SourceInfo struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Enabled      bool     `json:"enabled"`
	Capabilities []string `json:"capabilities"`
	Status       string   `json:"status"`
	Implemented  bool     `json:"implemented"`
	Selectable   bool     `json:"selectable"`
	Configured   bool     `json:"configured"`
	RuleSHA      string   `json:"rule_sha,omitempty"`
	RuleStatus   string   `json:"rule_status,omitempty"`
}

type Resolved struct {
	SchemaVersion int          `json:"schema_version"`
	Routing       string       `json:"routing"`
	Tags          []string     `json:"tags"`
	Cover         []string     `json:"cover"`
	Lyrics        []string     `json:"lyrics"`
	CJKFirst      []string     `json:"cjk_first"`
	Available     []SourceInfo `json:"available"`
	Source        string       `json:"source"`
	SavedNS       int64        `json:"saved_ns"`
	Warnings      []string     `json:"warnings"`
}

type override struct {
	SchemaVersion int      `json:"schema_version"`
	Routing       string   `json:"routing"`
	Tags          []string `json:"tags"`
	Cover         []string `json:"cover"`
	Lyrics        []string `json:"lyrics"`
	SavedNS       int64    `json:"saved_ns"`
}

type ValidationError struct {
	Message string
	Field   string
}

func (e *ValidationError) Error() string { return e.Message }

func Path(cfg config.Config) string { return filepath.Join(cfg.Server.DataDir, FileName) }

func validRouting(v string) bool { return v == "fixed" || v == "cjk_first" }

// Available enumerates installed rule files (including disabled/error rules)
// and the optional AcoustID entry. It deliberately loads rules without the
// secrets file: listing sources must not read cookies.
func Available(cfg config.Config) []SourceInfo {
	rs, errs := rules.LoadAll(cfg.Rules.Dir, "")
	out := make([]SourceInfo, 0, len(rs)+len(errs)+1)
	for _, r := range rs {
		caps := r.EffectiveCapabilities()
		status := "disabled"
		if r.Enabled {
			status = "ok"
		}
		out = append(out, SourceInfo{
			ID: r.ID, Name: r.Name, Enabled: r.Enabled, Capabilities: caps,
			Status: status, Implemented: true, Selectable: len(caps) > 0,
			Configured: true, RuleSHA: r.SHA, RuleStatus: r.Status,
		})
	}
	for _, e := range errs {
		id := e.ID
		if id == "" {
			id = filepath.Base(e.Path)
		}
		out = append(out, SourceInfo{
			ID: id, Name: id, Enabled: false, Capabilities: []string{},
			Status: "rule_error", Implemented: true, Selectable: false, Configured: false,
		})
	}
	out = append(out, acoustidAvailable(cfg))
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ID == "acoustid" {
			return false
		}
		if out[j].ID == "acoustid" {
			return true
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func acoustidAvailable(cfg config.Config) SourceInfo {
	a := SourceInfo{ID: "acoustid", Name: "AcoustID", Enabled: cfg.AcoustID.Enabled, Capabilities: []string{"tags"},
		Status: "disabled", Implemented: true, Selectable: false, Configured: false}
	keyOK, fpOK := false, false
	if strings.TrimSpace(cfg.AcoustID.APIKeyFile) != "" {
		if b, err := os.ReadFile(cfg.AcoustID.APIKeyFile); err == nil && strings.TrimSpace(string(b)) != "" {
			keyOK = true
		}
	}
	if strings.TrimSpace(cfg.AcoustID.FPCalcPath) != "" {
		if st, err := os.Stat(cfg.AcoustID.FPCalcPath); err == nil && !st.IsDir() {
			fpOK = true
		}
	}
	a.Configured = keyOK && fpOK
	if cfg.AcoustID.Enabled {
		switch {
		case !keyOK:
			a.Status = "missing_api_key"
		case !fpOK:
			a.Status = "missing_fpcalc"
		default:
			a.Status = "ok"
		}
	}
	return a
}

// Load resolves the current effective priority. A missing file is normal; a
// corrupt file is reported in warnings and falls back to config rather than
// breaking scraping.
func Load(cfg config.Config) Resolved {
	avail := Available(cfg)
	var ov *override
	warnings := []string{}
	raw, err := os.ReadFile(Path(cfg))
	if err == nil {
		var x override
		if jerr := json.Unmarshal(raw, &x); jerr != nil {
			warnings = append(warnings, "source_priority override is invalid; using config: "+jerr.Error())
		} else if x.SchemaVersion != 1 {
			warnings = append(warnings, fmt.Sprintf("source_priority override schema_version=%d; using config", x.SchemaVersion))
		} else if !validRouting(x.Routing) {
			warnings = append(warnings, fmt.Sprintf("source_priority override routing=%q invalid; using config", x.Routing))
		} else {
			ov = &x
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		warnings = append(warnings, "source_priority override unreadable; using config: "+err.Error())
	}
	source := "config"
	routing := cfg.SourcePriority.Routing
	tags, cover, lyrics := append([]string(nil), cfg.SourcePriority.Tags...), append([]string(nil), cfg.SourcePriority.Cover...), append([]string(nil), cfg.SourcePriority.Lyrics...)
	var savedNS int64
	if ov != nil {
		source = "override"
		routing = ov.Routing
		tags, cover, lyrics = append([]string(nil), ov.Tags...), append([]string(nil), ov.Cover...), append([]string(nil), ov.Lyrics...)
		savedNS = ov.SavedNS
	}
	if cfg.AcoustID.Enabled {
		// App key + fpcalc are enough today, but AcoustID requires a user key
		// for lookups from 2027-01-01. Surface the gap without blocking now.
		if strings.TrimSpace(cfg.AcoustID.UserKeyFile) == "" {
			warnings = append(warnings, "acoustid: user_key_file is empty; AcoustID requires a user key for lookups from 2027-01-01")
		} else if _, err := os.ReadFile(cfg.AcoustID.UserKeyFile); err != nil {
			warnings = append(warnings, "acoustid: user key is unreadable; AcoustID requires a user key for lookups from 2027-01-01")
		}
	}
	res := Resolved{SchemaVersion: 1, Routing: routing, Available: avail, Source: source, SavedNS: savedNS, Warnings: warnings}
	res.Tags, warnings = resolveChain("tags", tags, avail, warnings)
	res.Cover, warnings = resolveChain("cover", cover, avail, warnings)
	res.Lyrics, warnings = resolveChain("lyrics", lyrics, avail, warnings)
	res.CJKFirst = resolveCJK(cfg.SourcePriority.CJKFirst, avail)
	res.Warnings = warnings
	return res
}

func capability(a SourceInfo, kind string) bool {
	for _, c := range a.Capabilities {
		if c == kind {
			return true
		}
	}
	return false
}

func resolveChain(kind string, want []string, avail []SourceInfo, warnings []string) ([]string, []string) {
	byID := map[string]SourceInfo{}
	for _, a := range avail {
		byID[a.ID] = a
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(avail))
	for _, id := range want {
		a, ok := byID[id]
		if !ok {
			warnings = append(warnings, fmt.Sprintf("%s chain: unknown source %q skipped", kind, id))
			continue
		}
		if !a.Selectable || !capability(a, kind) {
			warnings = append(warnings, fmt.Sprintf("%s chain: source %q lacks %s capability skipped", kind, id, kind))
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	for _, a := range avail {
		if a.Selectable && capability(a, kind) && !seen[a.ID] {
			seen[a.ID] = true
			out = append(out, a.ID)
		}
	}
	return out, warnings
}

func resolveCJK(want []string, avail []SourceInfo) []string {
	byID := map[string]SourceInfo{}
	for _, a := range avail {
		byID[a.ID] = a
	}
	seen := map[string]bool{}
	var out []string
	for _, id := range want {
		a, ok := byID[id]
		if !ok || !a.Selectable || !capability(a, "tags") || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// Order returns the effective chain for a kind after applying cjk_first routing.
func (r Resolved) Order(kind string, cjk bool) []string {
	var chain []string
	switch kind {
	case "cover":
		chain = r.Cover
	case "lyrics":
		chain = r.Lyrics
	default:
		chain = r.Tags
	}
	if !cjk || r.Routing != "cjk_first" {
		return append([]string(nil), chain...)
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(chain)+len(r.CJKFirst))
	for _, id := range r.CJKFirst {
		if contains(chain, id) && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range chain {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

type Request struct {
	Routing string   `json:"routing"`
	Tags    []string `json:"tags"`
	Cover   []string `json:"cover"`
	Lyrics  []string `json:"lyrics"`
}

// Save validates and atomically writes the override. Installed capable sources
// omitted by the caller are appended, never dropped.
func Save(cfg config.Config, req Request) (Resolved, error) {
	if !validRouting(req.Routing) {
		return Resolved{}, &ValidationError{Field: "routing", Message: "routing must be fixed or cjk_first"}
	}
	avail := Available(cfg)
	for _, kind := range []string{"tags", "cover", "lyrics"} {
		var ids []string
		switch kind {
		case "tags":
			ids = req.Tags
		case "cover":
			ids = req.Cover
		default:
			ids = req.Lyrics
		}
		seen := map[string]bool{}
		for _, id := range ids {
			if seen[id] {
				return Resolved{}, &ValidationError{Field: kind, Message: fmt.Sprintf("duplicate source %q in %s", id, kind)}
			}
			seen[id] = true
			found := false
			for _, a := range avail {
				if a.ID != id {
					continue
				}
				found = true
				if !a.Selectable {
					return Resolved{}, &ValidationError{Field: kind, Message: fmt.Sprintf("source %q is not selectable", id)}
				}
				if !capability(a, kind) {
					return Resolved{}, &ValidationError{Field: kind, Message: fmt.Sprintf("source %q does not provide %s", id, kind)}
				}
				break
			}
			if !found {
				return Resolved{}, &ValidationError{Field: kind, Message: fmt.Sprintf("unknown source %q", id)}
			}
		}
	}
	tags, warnings := resolveChain("tags", req.Tags, avail, nil)
	cover, _ := resolveChain("cover", req.Cover, avail, nil)
	lyrics, _ := resolveChain("lyrics", req.Lyrics, avail, nil)
	_ = warnings
	ov := override{SchemaVersion: 1, Routing: req.Routing, Tags: tags, Cover: cover, Lyrics: lyrics, SavedNS: time.Now().UnixNano()}
	raw, err := json.MarshalIndent(ov, "", "  ")
	if err != nil {
		return Resolved{}, err
	}
	if err := os.MkdirAll(cfg.Server.DataDir, 0o700); err != nil {
		return Resolved{}, err
	}
	path := Path(cfg)
	tmp, err := os.CreateTemp(cfg.Server.DataDir, ".source-priority-")
	if err != nil {
		return Resolved{}, err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		cleanup()
		return Resolved{}, err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		cleanup()
		return Resolved{}, err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return Resolved{}, err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return Resolved{}, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return Resolved{}, err
	}
	return Load(cfg), nil
}
