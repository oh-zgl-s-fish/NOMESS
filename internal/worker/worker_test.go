package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/priority"
	"lyra/internal/testutil"
)

func workerFixture(t *testing.T) (config.Config, *catalog.Store, string) {
	t.Helper()
	root := t.TempDir()
	if err := testutil.WriteFLACBytes(filepath.Join(root, "A", "B", "01.flac"), testutil.Options{
		Comments: map[string][]string{"TITLE": {"Old Title"}, "ARTIST": {"Artist"}, "ALBUM": {"Album"}}, DurationMS: 5000,
	}); err != nil {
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
	return cfg, st, root
}

func runJob(t *testing.T, cfg config.Config, st *catalog.Store, kind string, payload any) (Summary, catalog.Job) {
	t.Helper()
	b, _ := json.Marshal(payload)
	j, err := st.EnqueueJob(context.Background(), kind, string(b), 0, "test")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := New(cfg, st).Run(context.Background(), false)
	if err != nil {
		t.Fatalf("worker run: %v", err)
	}
	got, _ := st.GetJob(context.Background(), j.ID)
	return sum, got
}

func TestUnconfirmedWriteIsRejectedAndFileUnchanged(t *testing.T) {
	cfg, st, root := workerFixture(t)
	_, scanJob := runJob(t, cfg, st, "scan", map[string]any{})
	if scanJob.State != "done" {
		t.Fatalf("scan job=%+v", scanJob)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	path := filepath.Join(root, items[0].RelPath)
	before, _ := os.ReadFile(path)
	// No notice_ack exists: the edit must be rejected before the writer runs.
	sum, job := runJob(t, cfg, st, "edit", map[string]any{
		"track_id": items[0].ID, "file_sig": items[0].FileSig, "fields": map[string]any{"title": "New"},
	})
	if job.State != "failed" || job.LastError != "notice_required" {
		t.Fatalf("unconfirmed job=%+v", job)
	}
	if sum.NoticeRequired != 1 {
		t.Fatalf("summary=%+v", sum)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("library file changed without notice acknowledgement")
	}
	// Confirm once, then the same edit completes through backup/verify.
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	_, done := runJob(t, cfg, st, "edit", map[string]any{
		"track_id": items[0].ID, "file_sig": items[0].FileSig, "fields": map[string]any{"title": "New Title"},
	})
	if done.State != "done" {
		t.Fatalf("confirmed edit job=%+v", done)
	}
	tr, _ := st.GetTrack(context.Background(), items[0].ID)
	tags, _ := st.Tags(context.Background(), tr.ID)
	found := false
	for _, tag := range tags {
		if tag.Field == "title" && tag.Value == "New Title" {
			found = true
		}
	}
	if !found {
		t.Fatalf("title was not applied: %+v", tags)
	}
	decisions, _ := st.DecisionsForTrack(context.Background(), tr.ID)
	if len(decisions) == 0 || decisions[0].VerifyState != "verified" {
		t.Fatalf("decision ledger=%+v", decisions)
	}
}

func TestRejectedCandidateStopsAutomaticScrape(t *testing.T) {
	cfg, st, _ := workerFixture(t)
	_, _ = runJob(t, cfg, st, "scan", map[string]any{})
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	detail, _ := json.Marshal(map[string]any{"fields": map[string]any{"title": "Bad Title", "artists": []string{"Bad Artist"}}})
	cid, err := st.InsertCandidate(context.Background(), catalog.Candidate{
		TrackID: items[0].ID, Kind: "tags", Provider: "test", ProviderID: "bad", Score: 0.1, DetailJSON: string(detail),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, job := runJob(t, cfg, st, "decision", map[string]any{
		"track_id": items[0].ID, "candidate_id": cid, "decision": "reject", "reason": "wrong match",
	})
	if job.State != "done" {
		t.Fatalf("reject job=%+v", job)
	}
	tr, err := st.GetTrack(context.Background(), items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr.State != "blacklisted" || tr.StateReason != "candidate_rejected" || !tr.AutoSuppressed {
		t.Fatalf("track after reject state=%s reason=%s suppressed=%v", tr.State, tr.StateReason, tr.AutoSuppressed)
	}
	// Even if a rescan puts the file back to state=new, the rejected mark
	// must keep it out of the scheduled/global auto-scrape path.
	if err := st.UpdateTrackState(context.Background(), tr.ID, "new", ""); err != nil {
		t.Fatal(err)
	}
	got, err := New(cfg, st).scrapeTracks(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range got {
		if it.ID == tr.ID {
			t.Fatalf("rejected track still selected for auto-scrape: %+v", it)
		}
	}
	if fields := New(cfg, st).missingCandidateFields(context.Background(), catalog.TrackItem{ID: tr.ID}); len(fields) != 0 {
		t.Fatalf("rejected track still has auto prefetched fields: %v", fields)
	}
}

func TestManualLyricsSaveTargetEmbedded(t *testing.T) {
	cfg, st, root := workerFixture(t)
	_, _ = runJob(t, cfg, st, "scan", map[string]any{})
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	_, job := runJob(t, cfg, st, "lyrics", map[string]any{
		"track_id": items[0].ID, "file_sig": items[0].FileSig,
		"lrc": "[00:00.00]line\n", "target": "embedded",
	})
	if job.State != "done" {
		t.Fatalf("lyrics job=%+v", job)
	}
	tr, err := st.GetTrack(context.Background(), items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !tr.LyricsEmbedded {
		t.Fatalf("embedded lyrics not recorded: %+v", tr)
	}
	if _, err := os.Stat(filepath.Join(root, "A", "B", "01.lrc")); !os.IsNotExist(err) {
		t.Fatalf("unexpected sidecar .lrc: %v", err)
	}
}

func TestTrackRejectStopsAutoScrapePersistently(t *testing.T) {
	cfg, st, _ := workerFixture(t)
	_, _ = runJob(t, cfg, st, "scan", map[string]any{})
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	detail, _ := json.Marshal(map[string]any{"fields": map[string]any{"title": "Candidate", "artists": []string{"Artist"}}})
	cid, err := st.InsertCandidate(context.Background(), catalog.Candidate{
		TrackID: items[0].ID, Kind: "tags", Provider: "test", ProviderID: "track-reject", Score: 0.9, DetailJSON: string(detail),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, job := runJob(t, cfg, st, "track_reject", map[string]any{
		"track_id": items[0].ID, "reason": "manual track rejection",
	})
	if job.State != "done" {
		t.Fatalf("track_reject job=%+v", job)
	}
	tr, err := st.GetTrack(context.Background(), items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr.State != "blacklisted" || tr.StateReason != "track_rejected" || !tr.AutoSuppressed {
		t.Fatalf("track after reject state=%s reason=%s suppressed=%v", tr.State, tr.StateReason, tr.AutoSuppressed)
	}
	c, err := st.GetCandidate(context.Background(), cid)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Rejected {
		t.Fatal("track-level reject did not mark remaining candidate rejected")
	}
	// A later rescan may reset state=new, but auto_suppressed must keep the
	// track out of both scheduled selection and per-track automatic writes.
	if err := st.UpdateTrackState(context.Background(), tr.ID, "new", ""); err != nil {
		t.Fatal(err)
	}
	got, err := New(cfg, st).scrapeTracks(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range got {
		if it.ID == tr.ID {
			t.Fatalf("suppressed track still selected for auto-scrape: %+v", it)
		}
	}
	if fields := New(cfg, st).missingCandidateFields(context.Background(), catalog.TrackItem{ID: tr.ID}); len(fields) != 0 {
		t.Fatalf("suppressed track still has auto prefetched fields: %v", fields)
	}
}

func TestManualFieldAcceptOverridesFailedAutomaticGate(t *testing.T) {
	cfg, st, _ := workerFixture(t)
	_, _ = runJob(t, cfg, st, "scan", map[string]any{})
	if err := st.AcceptNotice(context.Background(), "test", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	detail, _ := json.Marshal(map[string]any{"fields": map[string]any{"title": "Completely Different", "artists": []string{"Other"}}})
	cid, err := st.InsertCandidate(context.Background(), catalog.Candidate{
		TrackID: items[0].ID, Kind: "tags", Provider: "test", ProviderID: "x", Score: 0.1, DetailJSON: string(detail),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, job := runJob(t, cfg, st, "decision", map[string]any{
		"track_id": items[0].ID, "candidate_id": cid, "decision": "accept", "accept": []string{"title"},
	})
	if job.State != "done" {
		t.Fatalf("manual per-field accept should bypass automatic hard gates: %+v", job)
	}
	tags, _ := st.Tags(context.Background(), items[0].ID)
	found := false
	for _, tag := range tags {
		if tag.Field == "title" && tag.Value == "Completely Different" {
			found = true
		}
	}
	if !found {
		t.Fatalf("manual accept did not apply title: %+v", tags)
	}
}

func TestScrapeIndependentTagCoverLyricsChainsAndLedger(t *testing.T) {
	cfg, st, root := workerFixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/search/tags":
			_, _ = w.Write([]byte(`{"results":[{"id":"T1","title":"Old Title","artists":["Artist"],"album":"Album","genre":"Rock","duration_ms":5000}]}`))
		case "/search/cover":
			_, _ = w.Write([]byte(`{"results":[{"id":"C1","title":"Old Title","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
		case "/search/lyrics":
			_, _ = w.Write([]byte(`{"results":[{"id":"L1","title":"Old Title","artists":["Artist"],"album":"Album","duration_ms":5000}]}`))
		case "/lyrics/get":
			_, _ = w.Write([]byte(`{"syncedLyrics":"[00:00.00]Hello\n[00:01.00]World"}`))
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
	write("tagx.yaml", `version: 1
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
      path: /search/tags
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
        genre: {from: genre}
        duration_ms: {from: duration_ms, as: int}
`)
	write("coverx.yaml", `version: 1
id: coverx
name: Cover X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: `+srv.URL+`
capabilities: [cover]
search:
  - http:
      as: result
      path: /search/cover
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
        cover_url: {template: "`+srv.URL+`/img.png"}
`)
	write("lyricx.yaml", `version: 1
id: lyricx
name: Lyrics X
enabled: true
rate_per_sec: 2
allowed_hosts: [127.0.0.1]
base_url: `+srv.URL+`
capabilities: [lyrics]
search:
  - http:
      as: result
      path: /search/lyrics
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
lyrics:
  - http:
      as: lyric
      path: /lyrics/get
      query:
        id: "{{ candidate.provider_id }}"
      response: json
      assert:
        status: 200
        json_paths: [syncedLyrics]
  - bind:
      to: lyrics
      fields:
        lrc: {from: lyric.syncedLyrics}
        format: {const: lrc}
`)
	// Persist the override, not the config, to prove the next worker run uses
	// the API's saved priority file (the config default would otherwise order
	// musicbrainz/coverartarchive/lrclib ahead of these test rules).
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
	tr, _ := st.GetTrack(context.Background(), items[0].ID)
	if tr.CoverState != "embedded" || tr.LyricsState != "embedded" {
		t.Fatalf("cover/lyrics state=%s/%s", tr.CoverState, tr.LyricsState)
	}
	decisions, _ := st.DecisionsForTrack(context.Background(), items[0].ID)
	byAction := map[string]string{}
	for _, d := range decisions {
		if d.VerifyState != "verified" {
			continue
		}
		switch d.Action {
		case "tag":
			if d.Field == "genre" {
				byAction["genre"] = d.Provider
			}
		case "cover", "lyrics":
			byAction[d.Action] = d.Provider
		}
	}
	if byAction["genre"] != "tagx" || byAction["cover"] != "coverx" || byAction["lyrics"] != "lyricx" {
		t.Fatalf("per-field providers=%v decisions=%+v", byAction, decisions)
	}
	if _, err := os.Stat(filepath.Join(root, "A", "B", "cover.png")); !os.IsNotExist(err) {
		t.Fatalf("auto scrape unexpectedly wrote a sidecar cover: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "A", "B", "01.lrc")); !os.IsNotExist(err) {
		t.Fatalf("auto scrape unexpectedly wrote a lyrics sidecar: %v", err)
	}
	pids, _ := st.ProviderIDsForTrack(context.Background(), items[0].ID)
	entities := map[string]string{}
	for _, p := range pids {
		entities[p.Entity+":"+p.Provider] = p.ProviderID
	}
	if entities["track:tagx"] != "T1" || entities["cover:coverx"] != "C1" || entities["lyrics:lyricx"] != "L1" {
		t.Fatalf("provider_ids=%+v", pids)
	}
	// Candidates were persisted under their respective chain kinds.
	cands, _ := st.CandidatesForTrack(context.Background(), items[0].ID)
	seenKind := map[string]bool{}
	for _, c := range cands {
		seenKind[c.Kind+":"+c.Provider] = true
	}
	for _, want := range []string{"tags:tagx", "cover:coverx", "lyrics:lyricx"} {
		if !seenKind[want] {
			t.Fatalf("candidate kind/provider %s missing: %v", want, seenKind)
		}
	}
}
