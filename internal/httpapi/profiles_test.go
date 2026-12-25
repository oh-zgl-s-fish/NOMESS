package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/prefs"
	"lyra/internal/scanner"
	"lyra/internal/testutil"
)

func loginForProfiles(t *testing.T, f *apiFixture) string {
	t.Helper()
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("login status=%d body=%s", resp.StatusCode, b)
	}
	csrf := decodeMap(t, b)["csrf"].(string)
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/notice/accept", map[string]any{"accept": true}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("notice status=%d body=%s", resp.StatusCode, b)
	}
	return csrf
}

func profileDataBody(t *testing.T, mutate func(*prefs.Data)) json.RawMessage {
	t.Helper()
	d := prefs.DefaultData()
	if mutate != nil {
		mutate(&d)
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func getJSONMap(t *testing.T, c *http.Client, url string) map[string]any {
	t.Helper()
	resp, b := request(t, c, "GET", url, nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("GET %s status=%d body=%s", url, resp.StatusCode, b)
	}
	return decodeMap(t, b)
}

func createProfile(t *testing.T, f *apiFixture, csrf, name string) int64 {
	t.Helper()
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/profiles", map[string]any{"name": name}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 201 {
		t.Fatalf("create profile status=%d body=%s", resp.StatusCode, b)
	}
	return int64(decodeMap(t, b)["id"].(float64))
}

func postMultipart(t *testing.T, c *http.Client, url, field, filename string, data []byte, csrf string) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := readAll(resp)
	resp.Body.Close()
	return resp, b
}

func readAll(resp *http.Response) ([]byte, error) {
	var b bytes.Buffer
	_, err := b.ReadFrom(resp.Body)
	return b.Bytes(), err
}

func solidPNG(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestProfileCRUDDefaultActiveResetAndClone(t *testing.T) {
	f := newAPIFixture(t)
	csrf := loginForProfiles(t, f)
	list := getJSONMap(t, f.client, f.http.URL+"/api/profiles")
	if len(list["items"].([]any)) != 1 || int64(list["active_id"].(float64)) != 1 || int64(list["default_id"].(float64)) != 1 {
		t.Fatalf("initial list=%v", list)
	}
	if len(list["registry"].(map[string]any)["components"].([]any)) != 16 {
		t.Fatalf("registry components=%v", list["registry"])
	}
	work := createProfile(t, f, csrf, "Work")
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/profiles", map[string]any{
		"name": "Work A", "data": profileDataBody(t, func(d *prefs.Data) { d.Theme.DisplayName = "Work A" }),
	}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 201 {
		t.Fatalf("create data status=%d body=%s", resp.StatusCode, b)
	}
	work2 := int64(decodeMap(t, b)["id"].(float64))
	// data and clone_of are mutually exclusive, empty name is rejected.
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/profiles", map[string]any{
		"name": "Bad", "clone_of": 1, "data": profileDataBody(t, nil),
	}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 400 {
		t.Fatalf("data+clone status=%d", resp.StatusCode)
	}
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/profiles", map[string]any{"name": " "}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 400 {
		t.Fatalf("empty name status=%d", resp.StatusCode)
	}
	// Update text/data; switch default atomically.
	data := profileDataBody(t, func(d *prefs.Data) { d.Theme.Mode = "dark"; d.Theme.DisplayName = "Night" })
	resp, b = request(t, f.client, "PUT", f.http.URL+"/api/profiles/"+itoa(work), map[string]any{"name": "Work 2", "data": json.RawMessage(data)}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("update status=%d body=%s", resp.StatusCode, b)
	}
	if decodeMap(t, b)["data"].(map[string]any)["theme"].(map[string]any)["mode"] != "dark" {
		t.Fatalf("update data=%s", b)
	}
	resp, b = request(t, f.client, "PUT", f.http.URL+"/api/profiles/"+itoa(work), map[string]any{"is_default": true}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("set default status=%d body=%s", resp.StatusCode, b)
	}
	list = getJSONMap(t, f.client, f.http.URL+"/api/profiles")
	if int64(list["default_id"].(float64)) != work {
		t.Fatalf("default_id after switch=%v", list["default_id"])
	}
	defaults := 0
	for _, it := range list["items"].([]any) {
		if it.(map[string]any)["is_default"] == true {
			defaults++
		}
	}
	if defaults != 1 {
		t.Fatalf("defaults=%d", defaults)
	}
	resp, _ = request(t, f.client, "PUT", f.http.URL+"/api/profiles/"+itoa(work), map[string]any{"is_default": false}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 409 {
		t.Fatalf("demote default status=%d", resp.StatusCode)
	}
	resp, _ = request(t, f.client, "DELETE", f.http.URL+"/api/profiles/"+itoa(work), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 409 {
		t.Fatalf("delete default status=%d", resp.StatusCode)
	}
	// Activate the other profile; cookie is presentation-only and selectable.
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/profiles/"+itoa(work2)+"/activate", nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("activate status=%d body=%s", resp.StatusCode, b)
	}
	if !strings.Contains(resp.Header.Get("Set-Cookie"), "lyra_profile="+itoa(work2)) || !strings.Contains(strings.ToLower(resp.Header.Get("Set-Cookie")), "httponly") {
		t.Fatalf("activate cookie=%q", resp.Header.Get("Set-Cookie"))
	}
	current := getJSONMap(t, f.client, f.http.URL+"/api/profiles/current")
	if int64(current["id"].(float64)) != work2 || current["is_active"] != true {
		t.Fatalf("current=%v", current)
	}
	// Deleting the active profile falls back to the default and repoints cookie.
	resp, b = request(t, f.client, "DELETE", f.http.URL+"/api/profiles/"+itoa(work2), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("delete active status=%d body=%s", resp.StatusCode, b)
	}
	current = getJSONMap(t, f.client, f.http.URL+"/api/profiles/current")
	if int64(current["id"].(float64)) != work {
		t.Fatalf("fallback current=%v", current)
	}
	// Delete a non-default profile, then reset and clone the remaining default.
	resp, _ = request(t, f.client, "DELETE", f.http.URL+"/api/profiles/1", nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("delete old default status=%d body=%s", resp.StatusCode, b)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/profiles/"+itoa(work)+"/reset", nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("reset status=%d body=%s", resp.StatusCode, b)
	}
	rm := decodeMap(t, b)["data"].(map[string]any)["theme"].(map[string]any)
	if rm["mode"] != "light" {
		t.Fatalf("reset theme=%v", rm)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/profiles/"+itoa(work)+"/clone", nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 201 {
		t.Fatalf("clone status=%d body=%s", resp.StatusCode, b)
	}
	clone := decodeMap(t, b)
	if clone["name"] != "Work 2 副本" || clone["is_active"] != false || clone["is_default"] != false {
		t.Fatalf("clone=%v", clone)
	}
	// Default is protected while another profile exists; deleting the clone
	// leaves only the default, which is the last-profile case.
	resp, b = request(t, f.client, "DELETE", f.http.URL+"/api/profiles/"+itoa(work), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 409 || !strings.Contains(string(b), "default_profile_undeletable") {
		t.Fatalf("delete default status=%d body=%s", resp.StatusCode, b)
	}
	cloneID := int64(clone["id"].(float64))
	resp, _ = request(t, f.client, "DELETE", f.http.URL+"/api/profiles/"+itoa(cloneID), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("delete clone status=%d", resp.StatusCode)
	}
	resp, b = request(t, f.client, "DELETE", f.http.URL+"/api/profiles/"+itoa(work), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 409 || !strings.Contains(string(b), "last_profile_undeletable") {
		t.Fatalf("delete last status=%d body=%s", resp.StatusCode, b)
	}
}

func TestProfileImportExportStrict(t *testing.T) {
	f := newAPIFixture(t)
	csrf := loginForProfiles(t, f)
	resp, exportBody := request(t, f.client, "GET", f.http.URL+"/api/profiles/1/export", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("export status=%d body=%s", resp.StatusCode, exportBody)
	}
	doc := decodeMap(t, exportBody)
	if doc["assets_omitted"] != true || doc["schema_version"].(float64) != 1 {
		t.Fatalf("export doc=%v", doc)
	}
	if strings.Contains(string(exportBody), "token") || strings.Contains(string(exportBody), f.cfg.Library.Roots[0]) || strings.Contains(string(exportBody), "session") {
		t.Fatalf("export leaked forbidden content: %s", exportBody)
	}
	resp, b := request(t, f.client, "POST", f.http.URL+"/api/profiles/import", exportBody, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 201 {
		t.Fatalf("import status=%d body=%s", resp.StatusCode, b)
	}
	imported := decodeMap(t, b)
	if imported["is_default"] != false || imported["is_active"] != false {
		t.Fatalf("imported active/default=%v", imported)
	}
	// Unknown fields at either top level are rejected.
	var bad map[string]any
	_ = json.Unmarshal(exportBody, &bad)
	bad["token"] = "must-not-import"
	body, _ := json.Marshal(bad)
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/profiles/import", body, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 400 {
		t.Fatalf("import unknown status=%d", resp.StatusCode)
	}
	badData := map[string]any{
		"schema_version": 1, "name": "Bad", "assets_omitted": true,
		"data": map[string]any{"schema_version": 1, "token": "leak"},
	}
	body, _ = json.Marshal(badData)
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/profiles/import", body, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 400 {
		t.Fatalf("import nested unknown status=%d", resp.StatusCode)
	}
	// Image references cannot be imported without binaries.
	imgData := profileDataBody(t, func(d *prefs.Data) {
		d.Theme.Background = prefs.Background{Type: "image", Value: "", Asset: "background"}
	})
	body, _ = json.Marshal(map[string]any{"schema_version": 1, "name": "Image", "data": json.RawMessage(imgData), "assets_omitted": true})
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/profiles/import", body, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 400 {
		t.Fatalf("import image without asset status=%d", resp.StatusCode)
	}
}

func TestProfileAuthAndCookieIsNotAuth(t *testing.T) {
	f := newAPIFixture(t)
	anon := &http.Client{}
	for _, p := range []string{"/api/profiles", "/api/profiles/current", "/api/profiles/registry", "/api/profiles/1", "/api/profiles/1/export", "/api/profiles/1/background"} {
		resp, _ := request(t, anon, "GET", f.http.URL+p, nil, nil)
		if resp.StatusCode != 401 {
			t.Errorf("anon %s status=%d, want 401", p, resp.StatusCode)
		}
	}
	// A profile cookie alone must never authenticate an API or reveal a profile.
	req, _ := http.NewRequest("GET", f.http.URL+"/api/profiles", nil)
	req.Header.Set("Cookie", "lyra_profile=1")
	resp, _ := anon.Do(req)
	if resp.StatusCode != 401 {
		t.Fatalf("profile cookie alone authenticated /api/profiles: %d", resp.StatusCode)
	}
	csrf := loginForProfiles(t, f)
	// Mutations still require CSRF.
	resp, _ = request(t, f.client, "POST", f.http.URL+"/api/profiles", map[string]any{"name": "NoCSRF"}, nil)
	if resp.StatusCode != 403 {
		t.Fatalf("profile create without csrf status=%d", resp.StatusCode)
	}
	// Profiles carry no permission/write-policy keys.
	bad := profileDataBody(t, nil)
	var m map[string]any
	_ = json.Unmarshal(bad, &m)
	m["permissions"] = map[string]any{"write": true}
	mb, _ := json.Marshal(m)
	resp, _ = request(t, f.client, "PUT", f.http.URL+"/api/profiles/1", map[string]any{"data": json.RawMessage(mb)}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 400 {
		t.Fatalf("profile permissions injection status=%d", resp.StatusCode)
	}
	// Session/writable/notice state is not changed by profile CRUD.
	before := getJSONMap(t, f.client, f.http.URL+"/api/session")
	createProfile(t, f, csrf, "Presentation")
	after := getJSONMap(t, f.client, f.http.URL+"/api/session")
	for _, k := range []string{"authenticated", "csrf", "notice_ack", "writable", "version"} {
		if before[k] != after[k] {
			t.Fatalf("session %s changed by profile CRUD: %v -> %v", k, before[k], after[k])
		}
	}
}

func TestTracksSortAndStatsComponents(t *testing.T) {
	f := newAPIFixture(t)
	csrf := loginForProfiles(t, f)
	_ = csrf
	root := f.cfg.Library.Roots[0]
	if err := testutil.WriteFLACBytes(filepath.Join(root, "Zeta", "01.flac"), testutil.Options{
		Comments:   map[string][]string{"TITLE": {"Alpha"}, "ARTIST": {"Other Artist"}, "ALBUM": {"Other Album"}},
		DurationMS: 1000,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := (&scanner.Scanner{Roots: []string{root}}).Scan(context.Background(), f.store, false); err != nil {
		t.Fatal(err)
	}
	resp, b := request(t, f.client, "GET", f.http.URL+"/api/tracks?sort=title&order=asc", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("sorted tracks status=%d body=%s", resp.StatusCode, b)
	}
	m := decodeMap(t, b)
	if m["sort"] != "title" || m["order"] != "asc" {
		t.Fatalf("sort echo=%v/%v", m["sort"], m["order"])
	}
	items := m["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["title"] != "Alpha" || items[1].(map[string]any)["title"] != "Song" {
		t.Fatalf("title sort order=%v", items)
	}
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/tracks?sort=title&order=desc", nil, nil)
	if resp.StatusCode != 200 || decodeMap(t, b)["items"].([]any)[0].(map[string]any)["title"] != "Song" {
		t.Fatalf("desc sort body=%s", b)
	}
	resp, _ = request(t, f.client, "GET", f.http.URL+"/api/tracks?sort=evil", nil, nil)
	if resp.StatusCode != 400 {
		t.Fatalf("invalid sort status=%d", resp.StatusCode)
	}

	resp, b = request(t, f.client, "GET", f.http.URL+"/api/stats?components=kpi,trend,actions,saved_view_counts&range_days=30", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("components stats status=%d body=%s", resp.StatusCode, b)
	}
	cm := decodeMap(t, b)
	if _, ok := cm["track_count"]; ok {
		t.Fatal("component response leaked legacy top-level track_count")
	}
	comps := cm["components"].(map[string]any)
	for _, id := range []string{"kpi", "trend", "actions", "saved_view_counts"} {
		if _, ok := comps[id]; !ok {
			t.Fatalf("missing component %s in %v", id, comps)
		}
	}
	if _, ok := comps["sources"]; ok {
		t.Fatal("unrequested sources component returned")
	}
	kpi := comps["kpi"].(map[string]any)
	if int64(kpi["track_count"].(float64)) != 2 || kpi["scanned"] != true {
		t.Fatalf("kpi=%v", kpi)
	}
	trend := comps["trend"].(map[string]any)
	if int64(trend["range_days"].(float64)) != 30 || trend["has_trends"] != false || trend["trend_svg"] != "" {
		t.Fatalf("trend=%v", trend)
	}
	if len(comps["actions"].(map[string]any)["items"].([]any)) == 0 {
		t.Fatal("actions component empty")
	}
	if int64(comps["saved_view_counts"].(map[string]any)["total"].(float64)) == 0 {
		t.Fatal("saved_view_counts empty")
	}
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/stats?components=review,missing_cover_dirs,disk_cache,system_status", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("more components status=%d body=%s", resp.StatusCode, b)
	}
	cm = decodeMap(t, b)
	comps = cm["components"].(map[string]any)
	if _, ok := comps["review"].(map[string]any)["items"]; !ok {
		t.Fatal("review items missing")
	}
	for _, k := range []string{"cache_bytes", "database_bytes", "disk_free_bytes", "disk_total_bytes"} {
		if _, ok := comps["disk_cache"].(map[string]any)[k]; !ok {
			t.Fatalf("disk_cache missing %s: %v", k, comps["disk_cache"])
		}
	}
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/stats?components=bogus", nil, nil)
	if resp.StatusCode != 400 || !strings.Contains(string(b), "invalid_components") {
		t.Fatalf("unknown component status=%d body=%s", resp.StatusCode, b)
	}
	resp, _ = request(t, f.client, "GET", f.http.URL+"/api/stats?components=", nil, nil)
	if resp.StatusCode != 400 {
		t.Fatalf("empty components status=%d", resp.StatusCode)
	}
}

func TestProfileAssetsLimitsMagicContrastAndExport(t *testing.T) {
	f := newAPIFixture(t)
	csrf := loginForProfiles(t, f)
	p := createProfile(t, f, csrf, "Visual")
	url := func(suffix string) string { return f.http.URL + "/api/profiles/" + itoa(p) + suffix }
	white := solidPNG(t, color.RGBA{255, 255, 255, 255})
	resp, b := postMultipart(t, f.client, url("/background"), "file", "bg.png", white, csrf)
	if resp.StatusCode != 200 {
		t.Fatalf("background upload status=%d body=%s", resp.StatusCode, b)
	}
	pm := decodeMap(t, b)
	theme := pm["data"].(map[string]any)["theme"].(map[string]any)
	bg := theme["background"].(map[string]any)
	if bg["type"] != "image" || bg["asset"] != "background" {
		t.Fatalf("background data=%v", bg)
	}
	asset := pm["assets"].(map[string]any)["background"].(map[string]any)
	assetURL := asset["url"].(string)
	resp, body := request(t, f.client, "GET", f.http.URL+assetURL, nil, nil)
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" || !bytes.Equal(body, white) {
		t.Fatalf("asset get status=%d type=%s len=%d", resp.StatusCode, resp.Header.Get("Content-Type"), len(body))
	}
	// Assets are never public.
	resp, _ = request(t, &http.Client{}, "GET", f.http.URL+assetURL, nil, nil)
	if resp.StatusCode != 401 {
		t.Fatalf("unauthenticated asset status=%d", resp.StatusCode)
	}
	// Avatar uses the smaller 1 MiB limit.
	resp, b = postMultipart(t, f.client, url("/avatar"), "file", "a.png", white, csrf)
	if resp.StatusCode != 200 {
		t.Fatalf("avatar upload status=%d body=%s", resp.StatusCode, b)
	}
	pm = decodeMap(t, b)
	if pm["data"].(map[string]any)["theme"].(map[string]any)["avatar"] != "avatar" || pm["assets"].(map[string]any)["avatar"] == nil {
		t.Fatalf("avatar response=%v", pm)
	}
	// Cloning copies presentation data and uploaded assets.
	resp, b = request(t, f.client, "POST", url("/clone"), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 201 {
		t.Fatalf("clone assets status=%d body=%s", resp.StatusCode, b)
	}
	cloned := decodeMap(t, b)
	clonedTheme := cloned["data"].(map[string]any)["theme"].(map[string]any)
	clonedAssets := cloned["assets"].(map[string]any)
	if clonedTheme["background"].(map[string]any)["type"] != "image" || clonedAssets["background"] == nil || clonedAssets["avatar"] == nil {
		t.Fatalf("clone did not copy assets: %v", cloned)
	}
	resp, cbody := request(t, f.client, "GET", f.http.URL+clonedAssets["background"].(map[string]any)["url"].(string), nil, nil)
	if resp.StatusCode != 200 || !bytes.Equal(cbody, white) {
		t.Fatalf("cloned background status=%d len=%d", resp.StatusCode, len(cbody))
	}
	// A mid-grey background fails the 4.5:1 small-text contrast check.
	gray := solidPNG(t, color.RGBA{128, 128, 128, 255})
	resp, b = postMultipart(t, f.client, url("/background"), "file", "gray.png", gray, csrf)
	if resp.StatusCode != 400 || !strings.Contains(string(b), `"rule":"contrast"`) {
		t.Fatalf("contrast upload status=%d body=%s", resp.StatusCode, b)
	}
	// Bad magic and oversize avatars are rejected with a precise rule.
	resp, b = postMultipart(t, f.client, url("/avatar"), "file", "x.png", []byte("not an image"), csrf)
	if resp.StatusCode != 400 || !strings.Contains(string(b), `"rule":"image_type"`) {
		t.Fatalf("bad magic status=%d body=%s", resp.StatusCode, b)
	}
	huge := append([]byte(nil), white...)
	huge = append(huge, bytes.Repeat([]byte{0}, int(prefs.MaxAvatarBytes)+1)...)
	resp, b = postMultipart(t, f.client, url("/avatar"), "file", "big.png", huge, csrf)
	if resp.StatusCode != 400 || !strings.Contains(string(b), `"rule":"image_too_large"`) {
		t.Fatalf("oversize avatar status=%d body=%s", resp.StatusCode, b)
	}
	hugeBG := append([]byte(nil), white...)
	hugeBG = append(hugeBG, bytes.Repeat([]byte{0}, int(prefs.MaxBackgroundBytes)+1)...)
	resp, b = postMultipart(t, f.client, url("/background"), "file", "big.png", hugeBG, csrf)
	if resp.StatusCode != 400 || !strings.Contains(string(b), `"rule":"image_too_large"`) {
		t.Fatalf("oversize background status=%d body=%s", resp.StatusCode, b)
	}
	// Export never carries uploaded binaries or image references.
	resp, b = request(t, f.client, "GET", url("/export"), nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("export status=%d body=%s", resp.StatusCode, b)
	}
	doc := decodeMap(t, b)
	ex := doc["data"].(map[string]any)["theme"].(map[string]any)
	if ex["avatar"] != "" || ex["background"].(map[string]any)["type"] != "preset" || ex["background"].(map[string]any)["value"] != "ikb" || doc["assets_omitted"] != true {
		t.Fatalf("export not sanitized: %v", doc)
	}
	// Reset removes the stored assets and references.
	resp, b = request(t, f.client, "POST", url("/reset"), nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("reset status=%d body=%s", resp.StatusCode, b)
	}
	resp, _ = request(t, f.client, "GET", f.http.URL+assetURL, nil, nil)
	if resp.StatusCode != 404 {
		t.Fatalf("asset after reset status=%d", resp.StatusCode)
	}
	// A DB row with a traversing path must never read outside data_dir.
	if err := f.store.UpsertProfileAsset(context.Background(), catalog.ProfileAsset{ProfileID: 1, Kind: "avatar", Path: "../../etc/passwd", SHA256: "x", Bytes: 1}); err != nil {
		t.Fatal(err)
	}
	resp, b = request(t, f.client, "GET", f.http.URL+"/api/profiles/1/avatar", nil, nil)
	if resp.StatusCode == 200 || strings.Contains(string(b), "root:") {
		t.Fatalf("path traversal asset status=%d body=%s", resp.StatusCode, b)
	}
}

func TestThemeInjectionEscapesAndUsesSession(t *testing.T) {
	f := newAPIFixture(t)
	csrf := loginForProfiles(t, f)
	mal := `</script><img src=x onerror=alert(1)>`
	body := profileDataBody(t, func(d *prefs.Data) { d.Theme.DisplayName = mal })
	resp, b := request(t, f.client, "PUT", f.http.URL+"/api/profiles/1", map[string]any{"data": json.RawMessage(body)}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("update default status=%d body=%s", resp.StatusCode, b)
	}
	// Unauthenticated: default profile, injected vars + escaped boot payload.
	resp, page := request(t, &http.Client{}, "GET", f.http.URL+"/", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("shell status=%d", resp.StatusCode)
	}
	html := string(page)
	for _, want := range []string{`id="lyra-theme-vars"`, `id="lyra-boot-profile"`, `data-profile-id="1"`, `--lyra-theme-primary:#002FA7`, `data-theme="light"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("shell missing %q", want)
		}
	}
	if !strings.Contains(strings.ToLower(html), `data-theme-mode="light"`) {
		t.Fatalf("theme mode missing")
	}
	if strings.Contains(html, mal) || strings.Contains(html, "<img src=x") || strings.Contains(html, "</script><img") {
		t.Fatal("profile HTML was injected raw")
	}
	if !strings.Contains(html, `\u003c/script\u003e`) {
		t.Fatal("boot JSON did not HTML-escape the display name")
	}
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self' 'nonce-") || !strings.Contains(csp, "style-src 'self' 'nonce-") || !strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "style-src-attr 'unsafe-inline'") {
		t.Fatalf("CSP=%q", csp)
	}
	// Nonce in CSP must match injected tags.
	start := strings.Index(csp, "script-src 'self' 'nonce-")
	if start < 0 {
		t.Fatal("nonce missing")
	}
	start += len("script-src 'self' 'nonce-")
	end := strings.Index(csp[start:], "'")
	nonce := csp[start : start+end]
	if strings.Count(html, `nonce="`+nonce+`"`) < 2 {
		t.Fatalf("injected tags do not carry CSP nonce %q", nonce)
	}
	// Authenticated active profile changes injected values; the profile cookie
	// alone still does not authenticate an API request.
	p := createProfile(t, f, csrf, "Dark")
	darkBody := profileDataBody(t, func(d *prefs.Data) { d.Theme.Mode = "dark"; d.Theme.DisplayName = "Dark" })
	resp, b = request(t, f.client, "PUT", f.http.URL+"/api/profiles/"+itoa(p), map[string]any{"data": json.RawMessage(darkBody)}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("dark update status=%d body=%s", resp.StatusCode, b)
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/profiles/"+itoa(p)+"/activate", nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("activate dark status=%d body=%s", resp.StatusCode, b)
	}
	resp, page = request(t, f.client, "GET", f.http.URL+"/", nil, nil)
	html = string(page)
	for _, want := range []string{`data-profile-id="` + itoa(p) + `"`, `data-theme="dark"`, `data-theme-mode="dark"`, `--lyra-theme-ink:#F1F4FF`} {
		if !strings.Contains(html, want) {
			t.Fatalf("authenticated shell missing %q", want)
		}
	}
	// An authenticated browser with a stale profile id falls back to the
	// default instead of selecting an arbitrary id.
	u, _ := url.Parse(f.http.URL)
	f.client.Jar.SetCookies(u, []*http.Cookie{{Name: "lyra_profile", Value: "99999", Path: "/"}})
	resp, page = request(t, f.client, "GET", f.http.URL+"/", nil, nil)
	if resp.StatusCode != 200 || !strings.Contains(string(page), `data-profile-id="1"`) {
		t.Fatalf("stale profile cookie did not fall back to default")
	}
	// A cookie-bearing unauthenticated request must use the default, not the
	// active profile id from the cookie.
	anon := &http.Client{}
	req, _ := http.NewRequest("GET", f.http.URL+"/", nil)
	req.Header.Set("Cookie", "lyra_profile="+itoa(p))
	resp, err := anon.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	page, _ = readAll(resp)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(page), `data-profile-id="1"`) || strings.Contains(string(page), `data-profile-id="`+itoa(p)+`"`) {
		t.Fatalf("unauthenticated profile cookie changed the default shell")
	}
}

func TestThemeShellNoStoreNo304AfterProfileSwitch(t *testing.T) {
	f := newAPIFixture(t)
	csrf := loginForProfiles(t, f)
	p := createProfile(t, f, csrf, "Second")
	dark := profileDataBody(t, func(d *prefs.Data) { d.Theme.Mode = "dark" })
	resp, b := request(t, f.client, "PUT", f.http.URL+"/api/profiles/"+itoa(p), map[string]any{"data": json.RawMessage(dark)}, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("dark update status=%d body=%s", resp.StatusCode, b)
	}
	// Establish the old shell (default profile) before activation.
	resp, page := request(t, f.client, "GET", f.http.URL+"/", nil, nil)
	if resp.StatusCode != 200 || !strings.Contains(string(page), `data-profile-id="1"`) {
		t.Fatalf("initial shell status=%d", resp.StatusCode)
	}
	if got := resp.Header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("shell Cache-Control=%q", got)
	}
	if vary := resp.Header.Get("Vary"); !strings.Contains(vary, "Cookie") {
		t.Fatalf("shell Vary=%q", vary)
	}
	if resp.Header.Get("Last-Modified") != "" || resp.Header.Get("ETag") != "" {
		t.Fatalf("dynamic shell advertised a validator: Last-Modified=%q ETag=%q", resp.Header.Get("Last-Modified"), resp.Header.Get("ETag"))
	}
	resp, b = request(t, f.client, "POST", f.http.URL+"/api/profiles/"+itoa(p)+"/activate", nil, map[string]string{"X-CSRF-Token": csrf})
	if resp.StatusCode != 200 {
		t.Fatalf("activate status=%d body=%s", resp.StatusCode, b)
	}
	// Simulate a hard refresh carrying a stale validator from before the switch.
	stale := time.Now().Add(24 * time.Hour).UTC().Format(http.TimeFormat)
	for i := 0; i < 2; i++ {
		resp, page = request(t, f.client, "GET", f.http.URL+"/", nil, map[string]string{
			"If-Modified-Since": stale,
			"If-None-Match":     `"stale-shell"`,
		})
		if resp.StatusCode != 200 {
			t.Fatalf("shell conditional request %d status=%d, want 200 (never 304)", i, resp.StatusCode)
		}
		if !strings.Contains(string(page), `data-profile-id="`+itoa(p)+`"`) || !strings.Contains(string(page), `data-theme="dark"`) {
			t.Fatalf("shell request %d kept stale profile: %s", i, page)
		}
		if resp.Header.Get("Last-Modified") != "" || resp.Header.Get("ETag") != "" {
			t.Fatalf("shell conditional response %d advertised a validator", i)
		}
	}
	// /index.html takes the same shell path and must also avoid 304.
	resp, page = request(t, f.client, "GET", f.http.URL+"/index.html", nil, map[string]string{"If-Modified-Since": stale})
	if resp.StatusCode != 200 || !strings.Contains(string(page), `data-profile-id="`+itoa(p)+`"`) {
		t.Fatalf("index.html conditional status=%d", resp.StatusCode)
	}
}
