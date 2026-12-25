package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"lyra/internal/acoustid"
	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/match"
	"lyra/internal/priority"
	"lyra/internal/providers"
	"lyra/internal/testutil"
)

func TestApplyAcoustIDLocalFillsOnlyMissingEvidence(t *testing.T) {
	local := match.Local{Album: "Local Album", DurationMS: 200000}
	results := []acoustid.Result{{Title: "Fingerprinted", Artists: []string{"Artist"}, Album: "Other", DurationMS: 201000}}
	if !applyAcoustIDLocal(&local, results, 4000) {
		t.Fatal("missing title/artist should be filled")
	}
	if local.Title != "Fingerprinted" || len(local.Artists) != 1 || local.Album != "Local Album" || local.DurationMS != 200000 {
		t.Fatalf("local=%+v", local)
	}
}

func TestApplyAcoustIDLocalRejectsDisagreement(t *testing.T) {
	cases := []struct {
		name  string
		local match.Local
		r     acoustid.Result
	}{
		{"duration", match.Local{DurationMS: 200000}, acoustid.Result{Title: "Fingerprinted", Artists: []string{"A"}, DurationMS: 300000}},
		{"title", match.Local{Title: "Other"}, acoustid.Result{Title: "Fingerprinted", Artists: []string{"A"}, DurationMS: 200000}},
		{"artist", match.Local{Title: "Fingerprinted", Artists: []string{"B"}}, acoustid.Result{Title: "Fingerprinted", Artists: []string{"A"}, DurationMS: 200000}},
	}
	for _, tc := range cases {
		local := tc.local
		if applyAcoustIDLocal(&local, []acoustid.Result{tc.r}, 4000) {
			t.Fatalf("%s: should not fill; local=%+v", tc.name, local)
		}
	}
}

func TestApplyAcoustIDLocalMatchingHalfIdentity(t *testing.T) {
	local := match.Local{Title: "Song", DurationMS: 100000}
	if !applyAcoustIDLocal(&local, []acoustid.Result{{Title: "Song", Artists: []string{"A"}, DurationMS: 101000}}, 4000) {
		t.Fatal("matching title should allow artist fill")
	}
	if len(local.Artists) != 1 || local.Artists[0] != "A" {
		t.Fatalf("local=%+v", local)
	}
}

func TestSameArtistsNormalizesOrderAndCase(t *testing.T) {
	if !sameArtists([]string{"A", "b"}, []string{"B", "a"}) {
		t.Fatal("normalized sets should match")
	}
	if sameArtists([]string{"A"}, []string{"A", "B"}) {
		t.Fatal("extra artist must not match")
	}
}

func TestNewAcoustIDClientRequiresEnabledKeyAndFPCalc(t *testing.T) {
	cfg := config.Default()
	cfg.Server.DataDir = t.TempDir()
	key := filepath.Join(cfg.Server.DataDir, "acoustid.key")
	if err := os.WriteFile(key, []byte("app-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	fp := filepath.Join(cfg.Server.DataDir, "fpcalc")
	if err := os.WriteFile(fp, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	w := &Worker{Cfg: cfg}
	lim := providers.NewLimiter(2)
	bud := providers.NewBudget(10)
	if c, h := w.newAcoustIDClient(lim, bud); c != nil || h != nil {
		t.Fatal("disabled AcoustID must not build a client")
	}
	cfg.AcoustID.Enabled = true
	cfg.AcoustID.APIKeyFile = key
	cfg.AcoustID.FPCalcPath = fp
	w.Cfg = cfg
	c, h := w.newAcoustIDClient(lim, bud)
	if c == nil || h == nil {
		t.Fatal("enabled configured AcoustID should build a client")
	}
}

type aidDoer struct{ body []byte }

func (d aidDoer) Do(context.Context, *providers.Request) (*providers.Response, error) {
	return &providers.Response{Status: 200, Body: d.body}, nil
}

type aidRunner struct{}

func (aidRunner) Run(context.Context, string) (acoustid.Fingerprint, error) {
	return acoustid.Fingerprint{DurationMS: 5000, Fingerprint: "fp"}, nil
}

func TestFingerprintIdentityFeedsNormalTagsChain(t *testing.T) {
	root := t.TempDir()
	if err := testutil.WriteFLACBytes(filepath.Join(root, "A", "B", "01.flac"), testutil.Options{DurationMS: 5000}); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Server.DataDir = t.TempDir()
	cfg.Library.Roots = []string{root}
	cfg.Rules.Dir = t.TempDir()
	cfg.Rules.SecretsFile = filepath.Join(cfg.Rules.Dir, "secrets.yaml")
	cfg.Server.TokenFile = filepath.Join(cfg.Server.DataDir, "token")
	st, err := catalog.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if _, job := runJob(t, cfg, st, "scan", map[string]any{}); job.State != "done" {
		t.Fatalf("scan job=%+v", job)
	}
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 || items[0].Title != "" || len(items[0].Artists) != 0 || items[0].RootPath == "" {
		t.Fatalf("untagged track=%+v", items)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"id":"T1","title":"Fingerprinted","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
	}))
	defer srv.Close()
	if err := os.WriteFile(filepath.Join(cfg.Rules.Dir, "tagx.yaml"), []byte(`version: 1
id: tagx
name: Tag X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: `+srv.URL+`
capabilities: [tags]
search:
  - http:
      as: result
      path: /search
      response: json
      assert:
        status: 200
        json_paths: [results]
  - bind:
      from: result.results
      to: candidates
      fields:
        provider_id: {from: id}
        title: {from: title}
        artists: {from: artists}
        album: {from: album}
        duration_ms: {from: duration_ms, as: int}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := priority.Save(cfg, priority.Request{Routing: "fixed", Tags: []string{"tagx"}, Cover: []string{}, Lyrics: []string{}}); err != nil {
		t.Fatal(err)
	}
	aid := &acoustid.Client{
		Doer:   aidDoer{body: []byte(`{"status":"ok","results":[{"score":0.95,"recordings":[{"id":"R1","title":"Fingerprinted","artists":[{"name":"Artist"}],"duration":5,"releasegroups":[{"id":"RG1","title":"Album"}]}]}]}`)},
		Runner: aidRunner{}, Opt: acoustid.Options{MinScore: 0.8},
	}
	w := New(cfg, st)
	lim := providers.NewLimiter(2)
	bud := providers.NewBudget(20)
	rts, _ := w.loadProviders(context.Background(), lim, bud)
	prio := priority.Load(cfg)
	did, err := w.scrapeOne(context.Background(), items[0], rts, prio, bud, aid)
	if err != nil || !did {
		t.Fatalf("scrapeOne did=%v err=%v", did, err)
	}
	tags, _ := st.Tags(context.Background(), items[0].ID)
	got := map[string]string{}
	for _, tag := range tags {
		got[tag.Field] = tag.Value
	}
	if got["title"] != "Fingerprinted" || got["artists"] != "Artist" {
		t.Fatalf("tags=%v", got)
	}
}
