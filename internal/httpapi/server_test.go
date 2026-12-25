package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/scanner"
	"lyra/internal/testutil"
	"lyra/internal/worker"
)

type apiFixture struct {
	cfg    config.Config
	store  *catalog.Store
	server *Server
	http   *httptest.Server
	client *http.Client
	csrf   string
	token  string
	track  catalog.TrackItem
}

func newAPIFixture(t *testing.T) *apiFixture {
	t.Helper()
	root := t.TempDir()
	if err := testutil.WriteFLACBytes(filepath.Join(root, "Artist", "Album", "01.flac"), testutil.Options{
		Comments: map[string][]string{"TITLE": {"Song"}, "ARTIST": {"Artist"}, "ALBUM": {"Album"}},
		Picture:  true, Lyrics: "[00:00.00]line", DurationMS: 5000,
	}); err != nil {
		t.Fatal(err)
	}
	web := t.TempDir()
	if err := os.MkdirAll(filepath.Join(web, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(web, "index.html"), []byte(`<!doctype html><html lang="zh-CN" data-theme="light" data-density="comfortable"><head><meta charset="utf-8"><title>NOMESS SPA</title><link rel="stylesheet" href="/assets/app.css"></head><body><div id="app"></div><script src="/assets/app.js"></script></body></html>`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(web, "assets", "app.js"), []byte("console.log('lyra')"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Server.DataDir = t.TempDir()
	cfg.Server.WebDir = web
	cfg.Server.AutoWorker = false
	cfg.Server.TokenFile = filepath.Join(cfg.Server.DataDir, "token")
	cfg.Library.Roots = []string{root}
	cfg.Rules.Dir = t.TempDir()
	cfg.Rules.SecretsFile = filepath.Join(cfg.Rules.Dir, "secrets.yaml")
	st, err := catalog.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	sc := &scanner.Scanner{Roots: []string{root}}
	if _, err := sc.Scan(context.Background(), st, false); err != nil {
		t.Fatal(err)
	}
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	srv, err := New(cfg, st, "", "test-version")
	if err != nil {
		t.Fatal(err)
	}
	srv.LaunchWorker = func() bool { return false }
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	tok, err := os.ReadFile(cfg.Server.TokenFile)
	if err != nil {
		t.Fatal(err)
	}
	return &apiFixture{cfg: cfg, store: st, server: srv, http: ts, client: &http.Client{Jar: jar}, token: strings.TrimSpace(string(tok)), track: items[0]}
}

func request(t *testing.T, c *http.Client, method, url string, body any, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		switch b := body.(type) {
		case []byte:
			rd = bytes.NewReader(b)
		case string:
			rd = strings.NewReader(b)
		default:
			x, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			rd = bytes.NewReader(x)
		}
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, b
}

func decodeMap(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
	return m
}

func TestSessionStaticAndAuth(t *testing.T) {
	f := newAPIFixture(t)
	anon := &http.Client{}
	// GET /api/session is always 200; signed out has no CSRF.
	resp, b := request(t, anon, "GET", f.http.URL+"/api/session", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("session unauth status=%d", resp.StatusCode)
	}
	m := decodeMap(t, b)
	if m["authenticated"] != false || m["csrf"] != "" {
		t.Fatalf("unauth session=%v", m)
	}
	if m["version"] != "test-version" {
		t.Fatalf("version=%v", m["version"])
	}
	// Static shell is public (index, SPA deep link, assets).
	for _, p := range []string{"/", "/login", "/library", "/track/1", "/assets/app.js"} {
		resp, b = request(t, anon, "GET", f.http.URL+p, nil, nil)
		if resp.StatusCode != 200 {
			t.Errorf("public static %s status=%d", p, resp.StatusCode)
		}
		if p == "/assets/app.js" && !strings.Contains(string(b), "console.log") {
			t.Errorf("asset content missing")
		}
	}
	// Unknown API paths are JSON 404s, not the SPA fallback.
	resp, b = request(t, anon, "GET", f.http.URL+"/api/nope", nil, nil)
	if resp.StatusCode != 404 || !strings.Contains(string(b), `"error"`) {
		t.Fatalf("unknown api status=%d body=%s", resp.StatusCode, b)
	}
	// Every non-session API endpoint needs a session, especially media.
	for _, p := range []string{"/api/stats", "/api/tracks", "/api/tracks/1/cover", "/api/tracks/1/lyrics", "/api/jobs", "/api/sources", "/api/notice"} {
		resp, _ = request(t, anon, "GET", f.http.URL+p, nil, nil)
		if resp.StatusCode != 401 {
			t.Errorf("unauthenticated %s status=%d, want 401", p, resp.StatusCode)
		}
	}
	// Login token file is random, 0600, and there is no default credential.
	st, _ := os.Stat(f.cfg.Server.TokenFile)
	if st.Mode().Perm() != 0o600 || len(f.token) < 32 {
		t.Fatalf("token file mode=%o len=%d", st.Mode().Perm(), len(f.token))
	}
	resp, body := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("login status=%d body=%s", resp.StatusCode, body)
	}
	m = decodeMap(t, body)
	if m["authenticated"] != true || m["csrf"] == "" {
		t.Fatalf("login session=%v", m)
	}
	f.csrf = m["csrf"].(string)
	resp, body = request(t, f.client, "GET", f.http.URL+"/api/session", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("session after login=%d", resp.StatusCode)
	}
	if decodeMap(t, body)["csrf"] != f.csrf {
		t.Fatal("session CSRF changed")
	}
	// Cross-site login Origin is rejected.
	resp, _ = request(t, &http.Client{}, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, map[string]string{"Origin": "https://evil.invalid"})
	if resp.StatusCode != 403 {
		t.Fatalf("cross-origin login status=%d", resp.StatusCode)
	}
}

func TestEditRequiresCSRFNoticeAndDoesNotWriteLibrary(t *testing.T) {
	f := newAPIFixture(t)
	// Log in through the real handler.
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("login=%d %s", resp.StatusCode, b)
	}
	f.csrf = decodeMap(t, b)["csrf"].(string)
	payload := map[string]any{"file_sig": f.track.FileSig, "fields": map[string]any{"title": "Changed"}}

	// No CSRF token => 403 before any queueing.
	req, _ := http.NewRequest("POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", strings.NewReader(mustJSON(payload)))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = f.client.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("missing CSRF status=%d", resp.StatusCode)
	}
	// Valid CSRF but no notice ack => 409 notice_required.
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", payload, map[string]string{"X-CSRF-Token": f.csrf})
	if resp.StatusCode != 409 || !strings.Contains(string(b), "notice_required") {
		t.Fatalf("unconfirmed edit status=%d body=%s", resp.StatusCode, b)
	}
	// Accept the one-time global notice.
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/notice/accept", map[string]any{"accept": true}, map[string]string{"X-CSRF-Token": f.csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("notice accept status=%d body=%s", resp.StatusCode, b)
	}
	if decodeMap(t, b)["ack"] != true {
		t.Fatal("notice ack not true")
	}
	// Now the edit is accepted into the queue. serve must not write the file.
	path := filepath.Join(f.cfg.Library.Roots[0], f.track.RelPath)
	before, _ := os.ReadFile(path)
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", payload, map[string]string{"X-CSRF-Token": f.csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("edit status=%d body=%s", resp.StatusCode, b)
	}
	m := decodeMap(t, b)
	if m["job_id"] == nil || m["worker_started"] != false {
		t.Fatalf("edit response=%v", m)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("serve directly modified the library file")
	}
	// Stale file_sig is refused.
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", map[string]any{"file_sig": "stale", "fields": map[string]any{"title": "X"}}, map[string]string{"X-CSRF-Token": f.csrf})
	if resp.StatusCode != 409 {
		t.Fatalf("stale file_sig status=%d", resp.StatusCode)
	}
}

func TestTrackRejectEnqueuesAndNeedsNotice(t *testing.T) {
	f := newAPIFixture(t)
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatal("login failed")
	}
	csrf := decodeMap(t, b)["csrf"].(string)
	// Without notice ack the endpoint is gated like accept/reject.
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/reject", map[string]any{"reason": "wrong"}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 409 || !strings.Contains(string(b), "notice_required") {
		t.Fatalf("unconfirmed track reject status=%d body=%s", resp.StatusCode, b)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/notice/accept", map[string]any{"accept": true}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("notice accept status=%d body=%s", resp.StatusCode, b)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/reject", map[string]any{"reason": "wrong"}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("track reject status=%d body=%s", resp.StatusCode, b)
	}
	jobID := int64(decodeMap(t, b)["job_id"].(float64))
	j, err := f.store.GetJob(context.Background(), jobID)
	if err != nil {
		t.Fatal(err)
	}
	if j.Kind != "track_reject" {
		t.Fatalf("job kind=%s", j.Kind)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/reject", map[string]any{"track_ids": []int64{f.track.ID}}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("batch reject status=%d body=%s", resp.StatusCode, b)
	}
	batchID := int64(decodeMap(t, b)["job_id"].(float64))
	bj, err := f.store.GetJob(context.Background(), batchID)
	if err != nil {
		t.Fatal(err)
	}
	if bj.Kind != "track_reject_batch" {
		t.Fatalf("batch job kind=%s", bj.Kind)
	}
}

func TestLyricsSaveTargetIsCarriedToJob(t *testing.T) {
	f := newAPIFixture(t)
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatal("login failed")
	}
	csrf := decodeMap(t, b)["csrf"].(string)
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/notice/accept", map[string]any{"accept": true}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("notice accept=%d", resp.StatusCode)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/lyrics", map[string]any{
		"file_sig": f.track.FileSig, "lrc": "[00:00.00]line\n",
	}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("lyrics status=%d body=%s", resp.StatusCode, b)
	}
	jobID := int64(decodeMap(t, b)["job_id"].(float64))
	j, err := f.store.GetJob(context.Background(), jobID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(j.PayloadJSON, `"target":"embedded"`) {
		t.Fatalf("lyrics job payload=%s", j.PayloadJSON)
	}
}

func TestExternalFileChangeNeedsSecondConfirmation(t *testing.T) {
	f := newAPIFixture(t)
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatal("login failed")
	}
	csrf := decodeMap(t, b)["csrf"].(string)
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/notice/accept", map[string]any{"accept": true}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("notice accept=%d", resp.StatusCode)
	}
	path := filepath.Join(f.cfg.Library.Roots[0], f.track.RelPath)
	now := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"file_sig": f.track.FileSig, "fields": map[string]any{"title": "After External"}}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", payload, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 409 || !strings.Contains(string(b), "file_changed") {
		t.Fatalf("external change status=%d body=%s", resp.StatusCode, b)
	}
	payload["allow_external_change"] = true
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", payload, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("confirmed external change status=%d body=%s", resp.StatusCode, b)
	}
}

func TestStatsSQLAndGlobalScannedFlag(t *testing.T) {
	f := newAPIFixture(t)
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatal("login failed")
	}
	csrf := decodeMap(t, b)["csrf"].(string)
	_ = csrf
	// No daily snapshots yet => empty trend, no fake SVG.
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/stats", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("stats status=%d", resp.StatusCode)
	}
	m := decodeMap(t, b)
	var n int64
	_ = f.store.DB().QueryRowContext(context.Background(), "SELECT COUNT(*) FROM tracks").Scan(&n)
	if int64(m["track_count"].(float64)) != n {
		t.Fatalf("stats track_count=%v sql=%d", m["track_count"], n)
	}
	if m["has_trends"] != false || m["trend_svg"] != "" {
		t.Fatalf("fake trend: has=%v svg=%q", m["has_trends"], m["trend_svg"])
	}
	// A filtered result can be empty while the global scan state stays true.
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/tracks?filter=needs_review", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("tracks status=%d", resp.StatusCode)
	}
	m = decodeMap(t, b)
	if m["total"].(float64) != 0 {
		t.Fatalf("filtered total=%v", m["total"])
	}
	if m["scanned"] != true {
		t.Fatal("scanned flag followed a filtered empty result instead of global scan state")
	}
	// Real stats_daily data yields a server SVG with a left axis, bars and legend.
	if err := f.store.SaveStatsDaily(context.Background(), "2026-12-25", map[string]any{
		"tracks": 1, "cover_percent": 100.0, "lyrics_percent": 100.0, "tag_percent": map[string]any{"title": 100.0},
		"scraped_tracks": 2, "written": 1,
	}); err != nil {
		t.Fatal(err)
	}
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/stats", nil, nil)
	m = decodeMap(t, b)
	if m["has_trends"] != true {
		t.Fatal("trend missing after stats_daily insert")
	}
	svg, _ := m["trend_svg"].(string)
	for _, want := range []string{"lyra-trend", "lyra-trend-bar", "标签覆盖", "封面覆盖", "歌词覆盖", "%"} {
		if !strings.Contains(svg, want) {
			t.Errorf("trend svg missing %q", want)
		}
	}
	// Unauthenticated media stays denied.
	anon := &http.Client{}
	resp, _ = request(t, anon, "GET", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/cover", nil, nil)
	if resp.StatusCode != 401 {
		t.Fatalf("unauth cover status=%d", resp.StatusCode)
	}
}

func TestTrackDetailAndUnauthCoverDenied(t *testing.T) {
	f := newAPIFixture(t)
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatal("login failed")
	}
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/tracks/"+itoa(f.track.ID), nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("detail status=%d", resp.StatusCode)
	}
	m := decodeMap(t, b)
	for _, k := range []string{"track", "tags", "cover", "lyrics", "candidates", "history", "provider_ids"} {
		if _, ok := m[k]; !ok {
			t.Errorf("detail missing %s", k)
		}
	}
	// Auth cover endpoint returns the embedded PNG.
	resp, body := request(t, f.client, "GET", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/cover", nil, nil)
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		t.Fatalf("cover status=%d ct=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if len(body) == 0 {
		t.Fatal("cover body empty")
	}
}

func itoa(n int64) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(jsonNumber(n), "\"", ""), "\n", ""))
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestEditThenUndoRestoresTrackTagsThroughAPI(t *testing.T) {
	f := newAPIFixture(t)
	ctx := context.Background()
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("login status=%d", resp.StatusCode)
	}
	csrf := decodeMap(t, b)["csrf"].(string)
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/notice/accept", map[string]any{"accept": true}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("notice status=%d body=%s", resp.StatusCode, b)
	}
	editPayload := map[string]any{"file_sig": f.track.FileSig, "fields": map[string]any{"title": "Edited Title"}}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/edit", editPayload, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("edit enqueue status=%d body=%s", resp.StatusCode, b)
	}
	// A real one-shot worker performs the write (serve only queued it).
	if _, err := worker.New(f.cfg, f.store).Run(ctx, false); err != nil {
		t.Fatalf("worker edit run: %v", err)
	}
	tagValue := func() string {
		t.Helper()
		resp, b := request(t, f.client, "GET", f.http.URL+"/api/tracks/"+itoa(f.track.ID), nil, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("detail status=%d body=%s", resp.StatusCode, b)
		}
		m := decodeMap(t, b)
		tags, _ := m["tags"].([]any)
		for _, x := range tags {
			tag, _ := x.(map[string]any)
			if tag["field"] == "title" {
				return tag["value"].(string)
			}
		}
		return ""
	}
	if got := tagValue(); got != "Edited Title" {
		t.Fatalf("API title after edit=%q", got)
	}
	decisions, _ := f.store.DecisionsForTrack(ctx, f.track.ID)
	var decisionID int64
	for _, d := range decisions {
		if d.Action == "tag" && d.Field == "title" {
			decisionID = d.ID
		}
	}
	if decisionID == 0 {
		t.Fatalf("title decision missing: %+v", decisions)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/tracks/"+itoa(f.track.ID)+"/undo", map[string]any{"decision_id": decisionID}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 202 {
		t.Fatalf("undo enqueue status=%d body=%s", resp.StatusCode, b)
	}
	if _, err := worker.New(f.cfg, f.store).Run(ctx, false); err != nil {
		t.Fatalf("worker undo run: %v", err)
	}
	if got := tagValue(); got != "Song" {
		t.Fatalf("API title after undo=%q, want old value Song (track_tags was not resynced)", got)
	}
}
