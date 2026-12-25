package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultsMatchPlan(t *testing.T) {
	c := Default()
	if c.Server.Listen != "127.0.0.1:61280" || !c.Server.AutoWorker {
		t.Fatalf("server defaults=%+v", c.Server)
	}
	if c.Server.TokenFile != "/var/lib/lyra/token" || c.Write.Mode != "fill" || !c.Write.RetainBackups {
		t.Fatalf("path/write defaults=%+v %+v", c.Server, c.Write)
	}
	if c.Write.BackupKeepDays != 7 || c.Write.BackupMaxGB != 20 || c.Write.CoverName != "cover" || !c.Write.LyricsSidecar {
		t.Fatalf("write defaults=%+v", c.Write)
	}
	if c.Limits.RequestsPerRun != 200 || c.Limits.JSONMaxBytes != 2<<20 || c.Limits.AssetMaxBytes != 10<<20 {
		t.Fatalf("limit defaults=%+v", c.Limits)
	}
	if c.SourcePriority.Routing != "cjk_first" || len(c.SourcePriority.Tags) != 5 {
		t.Fatalf("priority defaults=%+v", c.SourcePriority)
	}
	if len(c.SourcePriority.Cover) != 5 || c.SourcePriority.Cover[0] != "coverartarchive" || c.Sources.UserAgent == "" || c.AcoustID.Enabled || c.AcoustID.MinScore != 0.80 {
		t.Fatalf("source defaults=%+v %+v %+v", c.SourcePriority, c.Sources, c.AcoustID)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("defaults invalid: %v", err)
	}
}

func TestTOMLOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.toml")
	toml := `
[server]
listen = "127.0.0.1:61281"
data_dir = "` + dir + `/data"
token_file = "` + dir + `/data/token"
auto_worker = false
[library]
roots = ["` + dir + `/music"]
follow_symlinks = true
[rules]
dir = "` + dir + `/sources"
[write]
mode = "force"
retain_backups = false
backup_keep_days = 3
backup_max_gb = 5
[limits]
requests_per_run = 10
[source_priority]
routing = "fixed"
tags = ["a","b"]
`
	if err := os.WriteFile(p, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Listen != "127.0.0.1:61281" || c.Server.AutoWorker || c.Write.Mode != "force" || c.Write.RetainBackups {
		t.Fatalf("overrides not applied: %+v %+v", c.Server, c.Write)
	}
	if c.Limits.RequestsPerRun != 10 || !c.Library.FollowSymlinks {
		t.Fatalf("limits/library not applied: %+v %+v", c.Limits, c.Library)
	}
	if c.DBPath() != filepath.Join(dir, "data", "lyra.db") {
		t.Fatalf("DBPath=%s", c.DBPath())
	}
}

func TestInvalidConfigRejected(t *testing.T) {
	c := Default()
	c.Write.Mode = "sometimes"
	if err := c.Validate(); err == nil {
		t.Fatal("invalid write mode accepted")
	}
	c = Default()
	c.Library.Roots = []string{"relative/music"}
	if err := c.Validate(); err == nil {
		t.Fatal("relative root accepted")
	}
	c = Default()
	c.SourcePriority.Routing = "magic"
	if err := c.Validate(); err == nil {
		t.Fatal("invalid routing accepted")
	}
	if _, err := Load("/definitely/not/here.toml"); err == nil {
		t.Fatal("missing explicit config accepted")
	}
}

func TestCJKFirstSourceOrder(t *testing.T) {
	c := Default()
	known := []string{"musicbrainz", "netease", "qq", "kugou", "migu", "extra"}
	got := c.SourceOrderFor("tags", known, false)
	if got[0] != "musicbrainz" {
		t.Fatalf("fixed order starts with %q", got[0])
	}
	got = c.SourceOrderFor("tags", known, true)
	if got[0] != "netease" || got[4] != "musicbrainz" || got[5] != "extra" {
		t.Fatalf("cjk order=%v", got)
	}
	c.SourcePriority.Routing = "fixed"
	got = c.SourceOrderFor("tags", known, true)
	if got[0] != "musicbrainz" {
		t.Fatalf("fixed routing still reordered: %v", got)
	}
}
