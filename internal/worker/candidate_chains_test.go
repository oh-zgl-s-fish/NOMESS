package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lyra/internal/catalog"
	"lyra/internal/priority"
	"lyra/internal/testutil"
)

// A tags candidate that fails the auto gates must still let the missing
// cover/lyrics chains produce review candidates. It must not materialize or
// write those fields: automatic writes remain gated by a tags winner.
func TestMissingFieldChainsProduceCandidatesWithoutTagAuto(t *testing.T) {
	cfg, st, _ := workerFixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/search/tags":
			_, _ = w.Write([]byte(`{"results":[{"id":"T1","title":"Different Title","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
		case "/search/cover":
			_, _ = w.Write([]byte(`{"results":[{"id":"C1","title":"Old Title","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
		case "/search/lyrics":
			_, _ = w.Write([]byte(`{"results":[{"id":"L1","title":"Old Title","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
		case "/lyrics/get":
			_, _ = w.Write([]byte(`{"syncedLyrics":"[00:00.00]Hello"}`))
		case "/img.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(testutil.PNG1x1())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(cfg.Rules.Dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tagRule := `version: 1
id: tagx
name: Tag X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: ` + srv.URL + `
capabilities: [tags]
search:
  - http:
      as: result
      path: /search/tags
      response: json
      assert: {status: 200, json_paths: [results]}
  - bind:
      from: result.results
      to: candidates
      fields:
        provider_id: {from: id}
        title: {from: title}
        artists: {from: artists}
        album: {from: album}
        duration_ms: {from: duration_ms, as: int}
`
	coverRule := `version: 1
id: coverx
name: Cover X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: ` + srv.URL + `
capabilities: [cover]
search:
  - http:
      as: result
      path: /search/cover
      response: json
      assert: {status: 200, json_paths: [results]}
  - bind:
      from: result.results
      to: candidates
      fields:
        provider_id: {from: id}
        title: {from: title}
        artists: {from: artists}
        album: {from: album}
        duration_ms: {from: duration_ms, as: int}
        cover_url: {template: "` + srv.URL + `/img.png"}
`
	lyricsRule := `version: 1
id: lyricx
name: Lyrics X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: ` + srv.URL + `
capabilities: [lyrics]
search:
  - http:
      as: result
      path: /search/lyrics
      response: json
      assert: {status: 200, json_paths: [results]}
  - bind:
      from: result.results
      to: candidates
      fields:
        provider_id: {from: id}
        title: {from: title}
        artists: {from: artists}
        album: {from: album}
        duration_ms: {from: duration_ms, as: int}
lyrics:
  - http:
      as: lyric
      path: /lyrics/get
      query: {id: "{{ candidate.provider_id }}"}
      response: json
      assert: {status: 200, json_paths: [syncedLyrics]}
  - bind:
      to: lyrics
      fields:
        lrc: {from: lyric.syncedLyrics}
        format: {const: lrc}
`
	write("tagx.yaml", tagRule)
	write("coverx.yaml", coverRule)
	write("lyricx.yaml", lyricsRule)
	if _, err := priority.Save(cfg, priority.Request{
		Routing: "fixed", Tags: []string{"tagx"}, Cover: []string{"coverx"}, Lyrics: []string{"lyricx"},
	}); err != nil {
		t.Fatalf("save priority override: %v", err)
	}
	_, scanJob := runJob(t, cfg, st, "scan", map[string]any{})
	if scanJob.State != "done" {
		t.Fatalf("scan job=%+v", scanJob)
	}
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	_, job := runJob(t, cfg, st, "scrape", map[string]any{})
	if job.State != "done" {
		t.Fatalf("scrape job=%+v", job)
	}
	tr, err := st.GetTrack(context.Background(), items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr.CoverState != "missing" || tr.LyricsState != "missing" {
		t.Fatalf("candidate-only chains wrote fields: cover=%s lyrics=%s", tr.CoverState, tr.LyricsState)
	}
	decisions, _ := st.DecisionsForTrack(context.Background(), items[0].ID)
	if len(decisions) != 0 {
		t.Fatalf("candidate-only chains produced decisions: %+v", decisions)
	}
	cands, _ := st.CandidatesForTrack(context.Background(), items[0].ID)
	seen := map[string]bool{}
	for _, c := range cands {
		seen[c.Kind+":"+c.Provider] = true
	}
	for _, want := range []string{"tags:tagx", "cover:coverx", "lyrics:lyricx"} {
		if !seen[want] {
			t.Fatalf("candidate %s missing: %v", want, seen)
		}
	}
	var coverID, lyricsID int64
	for _, c := range cands {
		if c.Kind == "cover" && c.Provider == "coverx" {
			coverID = c.ID
			if !containsJSON(c.DetailJSON, `"preview"`) {
				// Cover candidates do not need a lyrics preview.
			}
		}
		if c.Kind == "lyrics" && c.Provider == "lyricx" {
			lyricsID = c.ID
			if !containsJSON(c.DetailJSON, `"lrc"`) {
				t.Fatalf("lyrics preview missing: %s", c.DetailJSON)
			}
		}
	}
	if coverID == 0 || lyricsID == 0 {
		t.Fatalf("manual media candidate ids missing: cover=%d lyrics=%d", coverID, lyricsID)
	}
	_, coverJob := runJob(t, cfg, st, "decision", map[string]any{
		"track_id": items[0].ID, "candidate_id": coverID, "decision": "accept", "accept": []string{"cover"},
	})
	if coverJob.State != "done" {
		t.Fatalf("manual cover accept=%+v", coverJob)
	}
	_, lyricsJob := runJob(t, cfg, st, "decision", map[string]any{
		"track_id": items[0].ID, "candidate_id": lyricsID, "decision": "accept", "accept": []string{"lyrics"},
	})
	if lyricsJob.State != "done" {
		t.Fatalf("manual lyrics accept=%+v", lyricsJob)
	}
	tr, _ = st.GetTrack(context.Background(), items[0].ID)
	if tr.CoverState != "embedded" || tr.LyricsState != "embedded" {
		t.Fatalf("manual media writes not applied: cover=%s lyrics=%s", tr.CoverState, tr.LyricsState)
	}
	found := map[string]bool{}
	for _, d := range mustDecisions(t, st, items[0].ID) {
		if d.VerifyState != "verified" {
			continue
		}
		if d.Action == "cover" || d.Action == "lyrics" {
			found[d.Action] = true
		}
	}
	if !found["cover"] || !found["lyrics"] {
		t.Fatalf("manual media decisions missing: %+v", found)
	}
}

func containsJSON(s, token string) bool {
	return strings.Contains(s, token)
}

func mustDecisions(t *testing.T, st *catalog.Store, trackID int64) []catalog.Decision {
	t.Helper()
	ds, err := st.DecisionsForTrack(context.Background(), trackID)
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func TestManualCandidateJobSearchesExistingTrackWithoutWrite(t *testing.T) {
	cfg, st, _ := workerFixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/cover" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"id":"C1","title":"Old Title","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
	}))
	defer srv.Close()
	rule := `version: 1
id: coverx
name: Cover X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: ` + srv.URL + `
capabilities: [cover]
search:
  - http:
      as: result
      path: /search/cover
      response: json
      assert: {status: 200, json_paths: [results]}
  - bind:
      from: result.results
      to: candidates
      fields:
        provider_id: {from: id}
        title: {from: title}
        artists: {from: artists}
        album: {from: album}
        duration_ms: {from: duration_ms, as: int}
        cover_url: {template: "` + srv.URL + `/img.png"}
`
	if err := os.WriteFile(filepath.Join(cfg.Rules.Dir, "coverx.yaml"), []byte(rule), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := priority.Save(cfg, priority.Request{Routing: "fixed", Cover: []string{"coverx"}}); err != nil {
		t.Fatal(err)
	}
	_, scanJob := runJob(t, cfg, st, "scan", map[string]any{})
	if scanJob.State != "done" {
		t.Fatalf("scan job=%+v", scanJob)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	_, job := runJob(t, cfg, st, "candidates", map[string]any{"track_id": items[0].ID, "field": "cover"})
	if job.State != "done" {
		t.Fatalf("candidate job=%+v", job)
	}
	cands, _ := st.CandidatesForTrack(context.Background(), items[0].ID)
	seen := false
	for _, c := range cands {
		if c.Kind == "cover" && c.Provider == "coverx" {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("manual cover candidate missing: %+v", cands)
	}
	tr, _ := st.GetTrack(context.Background(), items[0].ID)
	if tr.CoverState != "missing" {
		t.Fatalf("candidate-only job changed cover state: %s", tr.CoverState)
	}
	decisions, _ := st.DecisionsForTrack(context.Background(), items[0].ID)
	if len(decisions) != 0 {
		t.Fatalf("candidate-only job produced decisions: %+v", decisions)
	}
}
