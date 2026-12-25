package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"lyra/internal/catalog"
)

func TestNoArgsOnlyStatusAndNoticeExitFive(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	rulesDir := filepath.Join(dir, "sources")
	root := filepath.Join(dir, "music")
	_ = os.MkdirAll(rulesDir, 0o755)
	_ = os.MkdirAll(root, 0o755)
	token := filepath.Join(data, "token")
	cfgPath := filepath.Join(dir, "config.toml")
	cfg := fmt.Sprintf(`
[server]
listen = "127.0.0.1:61280"
data_dir = %q
token_file = %q
auto_worker = false
[rules]
dir = %q
[library]
roots = [%q]
`, data, token, rulesDir, root)
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	// No arguments must only report status and must not initialize the DB.
	if code := run([]string{"--config", cfgPath}); code != 0 {
		t.Fatalf("status exit=%d", code)
	}
	if _, err := os.Stat(filepath.Join(data, "lyra.db")); !os.IsNotExist(err) {
		t.Fatalf("no-arg status created the database: %v", err)
	}
	// A queued write with no notice acknowledgement must exit 5.
	st, err := catalog.Open(filepath.Join(data, "lyra.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.EnqueueJob(context.Background(), "edit", `{}`, 0, "test"); err != nil {
		st.Close()
		t.Fatal(err)
	}
	st.Close()
	if code := run([]string{"--config", cfgPath, "work"}); code != 5 {
		t.Fatalf("unconfirmed WORK exit=%d, want 5", code)
	}
	// CLI notice accept records the single global ack without requiring web.
	if code := run([]string{"--config", cfgPath, "notice", "accept", "--yes"}); code != 0 {
		t.Fatalf("notice accept exit=%d", code)
	}
}

func TestParseJitterAndRange(t *testing.T) {
	for _, in := range []string{"", "0", "0s", "30m", "1.5s", "2h"} {
		if _, err := parseJitter(in); err != nil {
			t.Fatalf("parseJitter(%q): %v", in, err)
		}
	}
	if d, _ := parseJitter("30m"); d != 30*time.Minute {
		t.Fatalf("30m -> %v", d)
	}
	for _, in := range []string{"-1s", "abc", "30"} {
		if _, err := parseJitter(in); err == nil {
			t.Fatalf("parseJitter(%q) should fail", in)
		}
	}
	if d := jitterDuration(0); d != 0 {
		t.Fatalf("zero jitter -> %v", d)
	}
	oldRand, oldSleep := jitterRand, jitterSleep
	defer func() { jitterRand, jitterSleep = oldRand, oldSleep }()
	jitterRand = func(n int64) int64 { return n - 1 }
	if d := jitterDuration(30 * time.Minute); d != 30*time.Minute {
		t.Fatalf("upper bound jitter=%v", d)
	}
	jitterRand = func(int64) int64 { return 0 }
	if d := jitterDuration(30 * time.Minute); d != 0 {
		t.Fatalf("lower bound jitter=%v", d)
	}
	called := false
	jitterSleep = func(context.Context, time.Duration) error { called = true; return nil }
	jitterRand = func(int64) int64 { return 1 }
	if err := waitJitter(context.Background(), 0); err != nil || called {
		t.Fatalf("zero jitter must not sleep: err=%v called=%v", err, called)
	}
	if err := waitJitter(context.Background(), time.Second); err != nil || !called {
		t.Fatalf("explicit jitter should sleep: err=%v called=%v", err, called)
	}
}
