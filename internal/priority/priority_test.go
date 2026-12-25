package priority

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lyra/internal/config"
)

func ruleYAML(id, name string, caps []string, enabled bool) string {
	capLine := ""
	if len(caps) > 0 {
		capLine = "capabilities: [" + strings.Join(caps, ", ") + "]\n"
	}
	en := "false"
	if enabled {
		en = "true"
	}
	return "version: 1\nid: " + id + "\nname: " + name + "\nenabled: " + en + "\nrate_per_sec: 1\nallowed_hosts: [example.com]\nbase_url: https://example.com\n" + capLine + "search:\n  - http:\n      as: s\n      path: /s\n"
}

func priorityFixture(t *testing.T) (config.Config, string) {
	t.Helper()
	cfg := config.Default()
	cfg.Server.DataDir = t.TempDir()
	cfg.Rules.Dir = t.TempDir()
	cfg.Rules.SecretsFile = filepath.Join(cfg.Rules.Dir, "secrets.yaml")
	for _, r := range []struct {
		id, name string
		caps     []string
	}{
		{"alpha", "Alpha", []string{"tags"}},
		{"beta", "Beta", []string{"cover"}},
		{"gamma", "Gamma", []string{"lyrics"}},
		{"delta", "Delta", []string{"tags", "cover", "lyrics"}},
	} {
		if err := os.WriteFile(filepath.Join(cfg.Rules.Dir, r.id+".yaml"), []byte(ruleYAML(r.id, r.name, r.caps, true)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return cfg, cfg.Rules.Dir
}

func TestAvailableCapabilitiesAndAcoustIDStatus(t *testing.T) {
	cfg, _ := priorityFixture(t)
	av := Available(cfg)
	if len(av) != 5 {
		t.Fatalf("available=%d: %+v", len(av), av)
	}
	last := av[len(av)-1]
	if last.ID != "acoustid" || last.Enabled || last.Selectable || !last.Implemented || last.Status != "disabled" {
		t.Fatalf("acoustid status=%+v", last)
	}
	found := map[string][]string{}
	for _, a := range av {
		found[a.ID] = a.Capabilities
	}
	if strings.Join(found["alpha"], ",") != "tags" || strings.Join(found["beta"], ",") != "cover" || strings.Join(found["gamma"], ",") != "lyrics" {
		t.Fatalf("capabilities=%v", found)
	}
}

func TestAcoustIDMissingUserKeyIsWarning(t *testing.T) {
	cfg, _ := priorityFixture(t)
	key := filepath.Join(cfg.Server.DataDir, "acoustid.key")
	if err := os.WriteFile(key, []byte("app-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	fp := filepath.Join(cfg.Server.DataDir, "fpcalc")
	if err := os.WriteFile(fp, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.AcoustID.Enabled = true
	cfg.AcoustID.APIKeyFile = key
	cfg.AcoustID.FPCalcPath = fp
	res := Load(cfg)
	found := false
	for _, w := range res.Warnings {
		if strings.Contains(w, "acoustid: user_key_file is empty") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings=%v", res.Warnings)
	}
}

func TestAcoustIDReadyStatusWhenEnabled(t *testing.T) {
	cfg, _ := priorityFixture(t)
	key := filepath.Join(cfg.Server.DataDir, "acoustid.key")
	if err := os.WriteFile(key, []byte("app-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	fp := filepath.Join(cfg.Server.DataDir, "fpcalc")
	if err := os.WriteFile(fp, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.AcoustID.Enabled = true
	cfg.AcoustID.APIKeyFile = key
	cfg.AcoustID.FPCalcPath = fp
	a := acoustidAvailable(cfg)
	if !a.Enabled || !a.Configured || !a.Implemented || a.Selectable || a.Status != "ok" {
		t.Fatalf("acoustid ready status=%+v", a)
	}
	cfg.AcoustID.APIKeyFile = filepath.Join(cfg.Server.DataDir, "missing.key")
	a = acoustidAvailable(cfg)
	if a.Status != "missing_api_key" || a.Configured {
		t.Fatalf("acoustid missing key status=%+v", a)
	}
}

func TestLoadConfigFallbackFiltersAndAppends(t *testing.T) {
	cfg, _ := priorityFixture(t)
	cfg.SourcePriority.Routing = "fixed"
	cfg.SourcePriority.Tags = []string{"beta", "delta", "missing", "delta"}
	cfg.SourcePriority.Cover = []string{"alpha", "beta"}
	cfg.SourcePriority.Lyrics = []string{"gamma"}
	cfg.SourcePriority.CJKFirst = []string{"alpha", "missing"}
	res := Load(cfg)
	if res.Source != "config" || res.Routing != "fixed" {
		t.Fatalf("source/routing=%s/%s", res.Source, res.Routing)
	}
	// beta lacks tags; missing is dropped; delta deduped; alpha (unlisted but capable) is appended.
	if got := strings.Join(res.Tags, ","); got != "delta,alpha" {
		t.Fatalf("tags=%s", got)
	}
	if got := strings.Join(res.Cover, ","); got != "beta,delta" {
		t.Fatalf("cover=%s", got)
	}
	if got := strings.Join(res.Lyrics, ","); got != "gamma,delta" {
		t.Fatalf("lyrics=%s", got)
	}
	if got := strings.Join(res.CJKFirst, ","); got != "alpha" {
		t.Fatalf("cjk=%s", got)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("expected warnings for unknown/incapable config ids")
	}
}

func TestSaveValidatesAndPersists(t *testing.T) {
	cfg, _ := priorityFixture(t)
	cfg.SourcePriority.Routing = "cjk_first"
	cfg.SourcePriority.CJKFirst = []string{"gamma", "alpha"}
	res, err := Save(cfg, Request{Routing: "cjk_first", Tags: []string{"alpha"}, Cover: []string{"beta"}, Lyrics: []string{"gamma"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != "override" || res.SavedNS == 0 {
		t.Fatalf("saved=%+v", res)
	}
	if strings.Join(res.Tags, ",") != "alpha,delta" || strings.Join(res.Cover, ",") != "beta,delta" || strings.Join(res.Lyrics, ",") != "gamma,delta" {
		t.Fatalf("appended chains=%v %v %v", res.Tags, res.Cover, res.Lyrics)
	}
	if got := strings.Join(res.Order("tags", true), ","); got != "alpha,delta" {
		t.Fatalf("cjk order=%s", got)
	}
	b, err := os.ReadFile(Path(cfg))
	if err != nil || !strings.Contains(string(b), `"routing": "cjk_first"`) {
		t.Fatalf("override file err=%v content=%s", err, b)
	}
	if st, _ := os.Stat(Path(cfg)); st.Mode().Perm() != 0o600 {
		t.Fatalf("override mode=%o", st.Mode().Perm())
	}
	// A second Load sees the persisted override.
	res2 := Load(cfg)
	if res2.Source != "override" || strings.Join(res2.Tags, ",") != "alpha,delta" || res2.SavedNS == 0 {
		t.Fatalf("reload=%+v", res2)
	}

	bad := []Request{
		{Routing: "magic", Tags: []string{"alpha"}, Cover: []string{"beta"}, Lyrics: []string{"gamma"}},
		{Routing: "fixed", Tags: []string{"beta"}, Cover: []string{"beta"}, Lyrics: []string{"gamma"}},
		{Routing: "fixed", Tags: []string{"alpha", "alpha"}, Cover: []string{"beta"}, Lyrics: []string{"gamma"}},
		{Routing: "fixed", Tags: []string{"nope"}, Cover: []string{"beta"}, Lyrics: []string{"gamma"}},
		{Routing: "fixed", Tags: []string{"acoustid"}, Cover: []string{"beta"}, Lyrics: []string{"gamma"}},
	}
	for i, req := range bad {
		if _, err := Save(cfg, req); err == nil {
			t.Fatalf("bad request %d accepted: %+v", i, req)
		}
	}
}

func TestCorruptOverrideFallsBack(t *testing.T) {
	cfg, _ := priorityFixture(t)
	if err := os.WriteFile(Path(cfg), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	res := Load(cfg)
	if res.Source != "config" || len(res.Warnings) == 0 {
		t.Fatalf("corrupt fallback=%+v", res)
	}
}
