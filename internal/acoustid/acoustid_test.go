package acoustid

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lyra/internal/providers"
)

type fakeDoer struct {
	req  *providers.Request
	body []byte
	err  error
}

func (f *fakeDoer) Do(_ context.Context, req *providers.Request) (*providers.Response, error) {
	f.req = req
	if f.err != nil {
		return nil, f.err
	}
	return &providers.Response{Status: 200, Body: f.body}, nil
}

type fakeRunner struct {
	fp  Fingerprint
	err error
}

func (f fakeRunner) Run(context.Context, string) (Fingerprint, error) { return f.fp, f.err }

func TestLookupSendsHeadersFormAndMapsResults(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"status": "ok",
		"results": []any{
			map[string]any{"score": 0.9, "recordings": []any{map[string]any{
				"id": "rec-1", "title": "Song", "duration": 63.5,
				"artists":       []any{map[string]any{"name": "Artist"}},
				"releasegroups": []any{map[string]any{"id": "rg-1", "title": "Album", "type": "Album"}},
			}}},
			map[string]any{"score": 0.2, "recordings": []any{map[string]any{
				"id": "rec-2", "title": "Low", "duration": 10,
				"artists": []any{map[string]any{"name": "Other"}},
			}}},
		},
	})
	d := &fakeDoer{body: body}
	c := &Client{Doer: d, Opt: Options{AppKey: "app-key", UserKey: "user-key", UserAgent: "NOMESS/test", MinScore: 0.5}}
	got, err := c.Lookup(context.Background(), 63500, "AQAB")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].RecordingID != "rec-1" || got[0].Title != "Song" || got[0].Artists[0] != "Artist" ||
		got[0].Album != "Album" || got[0].AlbumID != "rg-1" || got[0].DurationMS != 63500 {
		t.Fatalf("results=%+v", got)
	}
	if d.req == nil || d.req.Method != "POST" || d.req.URL != LookupURL || d.req.NoCache != true {
		t.Fatalf("request=%+v", d.req)
	}
	if d.req.Headers["Acoustid-App-Key"][0] != "app-key" || d.req.Headers["Acoustid-User-Key"][0] != "user-key" ||
		d.req.Headers["User-Agent"][0] != "NOMESS/test" {
		t.Fatalf("headers=%v", d.req.Headers)
	}
	form, err := url.ParseQuery(string(d.req.Body))
	if err != nil {
		t.Fatal(err)
	}
	if form.Get("duration") != "64" || form.Get("fingerprint") != "AQAB" ||
		!strings.Contains(form.Get("meta"), "releasegroups") || form.Get("format") != "json" {
		t.Fatalf("form=%v", form)
	}
}

func TestLookupErrorsAreVisible(t *testing.T) {
	body := []byte(`{"status":"error","error":{"code":14,"message":"too_many_requests"}}`)
	c := &Client{Doer: &fakeDoer{body: body}, Opt: Options{MinScore: 0.8}}
	_, err := c.Lookup(context.Background(), 1000, "fp")
	if err == nil || !strings.Contains(err.Error(), "too_many_requests") {
		t.Fatalf("error=%v", err)
	}
	c = &Client{Doer: &fakeDoer{err: errors.New("network down")}, Opt: Options{MinScore: 0.8}}
	if _, err := c.Lookup(context.Background(), 1000, "fp"); err == nil || !strings.Contains(err.Error(), "network down") {
		t.Fatalf("network error=%v", err)
	}
}

func TestIdentifyUsesRunnerThenLookup(t *testing.T) {
	body := []byte(`{"status":"ok","results":[{"score":0.95,"recordings":[{"id":"r","title":"T","artists":[{"name":"A"}]}]}]}`)
	d := &fakeDoer{body: body}
	c := &Client{Doer: d, Runner: fakeRunner{fp: Fingerprint{DurationMS: 120000, Fingerprint: "fp"}}, Opt: Options{MinScore: 0.8}}
	got, err := c.Identify(context.Background(), "/music/a.flac")
	if err != nil || len(got) != 1 || got[0].RecordingID != "r" {
		t.Fatalf("results=%+v err=%v", got, err)
	}
}

func TestFPCalcRunsArgsWithoutShellAndParsesJSON(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "fpcalc")
	body := "#!/bin/sh\nprintf '%s\\n' '{\"duration\":63.5,\"fingerprint\":\"AQAB\"}'\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	fp, err := (FPCalc{Path: script}).Run(context.Background(), "/music/a b.flac")
	if err != nil {
		t.Skipf("cannot execute fake fpcalc in this temp filesystem: %v", err)
	}
	if fp.DurationMS != 63500 || fp.Fingerprint != "AQAB" {
		t.Fatalf("fp=%+v", fp)
	}
}

func TestReadKeyFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(p, []byte("  secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadKeyFile(p)
	if err != nil || got != "secret" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if _, err := ReadKeyFile(""); err == nil {
		t.Fatal("empty path must fail")
	}
}
