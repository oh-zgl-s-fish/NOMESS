package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"lyra/internal/priority"
)

func writePriorityRule(t *testing.T, f *apiFixture, id, caps string) {
	t.Helper()
	body := "version: 1\nid: " + id + "\nname: " + id + "\nenabled: true\nrate_per_sec: 1\nallowed_hosts: [example.com]\nbase_url: https://example.com\ncapabilities: [" + caps + "]\nsearch:\n  - http:\n      as: s\n      path: /s\n"
	if err := os.WriteFile(filepath.Join(f.cfg.Rules.Dir, id+".yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSourcePriorityAPIAuthCSRFAndPersistence(t *testing.T) {
	f := newAPIFixture(t)
	for _, method := range []string{"GET", "PUT"} {
		resp, _ := request(t, &http.Client{}, method, f.http.URL+"/api/source-priority", map[string]any{}, nil)
		if resp.StatusCode != 401 {
			t.Fatalf("anon %s source-priority status=%d", method, resp.StatusCode)
		}
	}
	csrf := loginForProfiles(t, f)
	writePriorityRule(t, f, "tagx", "tags")
	writePriorityRule(t, f, "coverx", "cover")
	writePriorityRule(t, f, "lyricx", "lyrics")
	// PUT without CSRF is rejected.
	resp, _ := request(t, f.client, "PUT", f.http.URL+"/api/source-priority", map[string]any{
		"routing": "fixed", "tags": []string{"tagx"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"},
	}, nil)
	if resp.StatusCode != 403 {
		t.Fatalf("PUT without csrf status=%d", resp.StatusCode)
	}
	resp, b := request(t, f.client, "GET", f.http.URL+"/api/source-priority", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("GET status=%d body=%s", resp.StatusCode, b)
	}
	got := decodeMap(t, b)
	if got["schema_version"].(float64) != 1 || got["source"] != "config" {
		t.Fatalf("GET payload=%v", got)
	}
	if len(got["available"].([]any)) < 4 {
		t.Fatalf("available too small: %v", got["available"])
	}
	foundAcoustID := false
	for _, x := range got["available"].([]any) {
		a := x.(map[string]any)
		if a["id"] == "acoustid" {
			foundAcoustID = true
			if a["enabled"] != false || a["selectable"] != false || a["status"] != "disabled" || a["implemented"] != true {
				t.Fatalf("acoustid must not look enabled: %v", a)
			}
		}
	}
	if !foundAcoustID {
		t.Fatal("acoustid missing from available")
	}
	// Valid save; unlisted installed sources must be appended, not lost.
	resp, b = request(t, f.client, "PUT", f.http.URL+"/api/source-priority", map[string]any{
		"routing": "cjk_first", "tags": []string{"tagx"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"},
	}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("PUT status=%d body=%s", resp.StatusCode, b)
	}
	res := decodeMap(t, b)
	if res["source"] != "override" || res["routing"] != "cjk_first" {
		t.Fatalf("PUT payload=%v", res)
	}
	if got := res["tags"].([]any); len(got) != 1 || got[0] != "tagx" {
		t.Fatalf("tags=%v", got)
	}
	if _, err := os.Stat(priority.Path(f.cfg)); err != nil {
		t.Fatalf("override file not written: %v", err)
	}
	// Second GET reads override.
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/source-priority", nil, nil)
	if resp.StatusCode != 200 || decodeMap(t, b)["source"] != "override" {
		t.Fatalf("GET after save=%s", b)
	}
	// Strict validation.
	bad := []map[string]any{
		{"routing": "fixed", "tags": []string{"tagx"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"}, "cjk_first": []string{"tagx"}},
		{"routing": "fixed", "tags": []string{"tagx", "tagx"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"}},
		{"routing": "fixed", "tags": []string{"coverx"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"}},
		{"routing": "fixed", "tags": []string{"missing"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"}},
		{"routing": "fixed", "tags": []string{"acoustid"}, "cover": []string{"coverx"}, "lyrics": []string{"lyricx"}},
	}
	for i, body := range bad {
		resp, _ := request(t, f.client, "PUT", f.http.URL+"/api/source-priority", body, map[string]string{"X-CSRF-Token": csrf})
		if resp.StatusCode != 400 {
			t.Fatalf("bad body %d accepted status=%d", i, resp.StatusCode)
		}
	}
}
