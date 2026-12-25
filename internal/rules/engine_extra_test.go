package rules

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"

	"lyra/internal/providers"
)

func TestHTTPTextAndBytesModes(t *testing.T) {
	r := &Rule{ID: "x", BaseURL: "https://example.invalid", AllowedHosts: []string{"example.invalid"},
		Search: []Step{
			{HTTP: &HTTPConfig{As: "txt", Path: "/text", Response: "text"}},
			{HTTP: &HTTPConfig{As: "img", Path: "/img", Response: "bytes", Assert: &AssertConfig{Status: 200, Magic: "png"}}},
		}}
	doer := &FixtureDoer{Provider: "x", Responses: map[string]*providers.Response{
		"txt": {Status: 200, Header: http.Header{"Content-Type": []string{"text/plain"}}, Body: []byte("[00:00.00]line")},
		"img": {Status: 200, Header: http.Header{"Content-Type": []string{"image/png"}}, Body: []byte{0x89, 0x50, 0x4e, 0x47, 1, 2, 3}},
	}}
	env := map[string]any{}
	e := NewEngine(r, doer)
	if err := e.RunSection(context.Background(), "search", env); err != nil {
		t.Fatal(err)
	}
	if env["txt"] != "[00:00.00]line" {
		t.Fatalf("text mode=%v", env["txt"])
	}
	b, ok := env["img"].([]byte)
	if !ok || len(b) != 7 || b[0] != 0x89 {
		t.Fatalf("bytes mode=%T %v", env["img"], env["img"])
	}
	// A wrong magic must be classified as a schema failure, not no-result.
	r.Search[1].HTTP.Assert.Magic = "jpeg"
	if err := e.RunSection(context.Background(), "search", map[string]any{}); err == nil {
		t.Fatal("wrong magic assertion passed")
	}
}

func TestSignPrimitives(t *testing.T) {
	r := &Rule{ID: "x", Search: []Step{
		{Sign: &SignConfig{As: "md5sig", Algorithm: "md5", Value: "abc"}},
		{Sign: &SignConfig{As: "hmac", Algorithm: "hmac_sha256", Key: "key", Value: "abc"}},
		{Sign: &SignConfig{As: "b64", Algorithm: "base64", Value: "abc"}},
	}}
	env := map[string]any{}
	if err := NewEngine(r, nil).RunSection(context.Background(), "search", env); err != nil {
		t.Fatal(err)
	}
	if env["md5sig"] != "900150983cd24fb0d6963f7d28e17f72" {
		t.Fatalf("md5=%v", env["md5sig"])
	}
	m := hmac.New(sha256.New, []byte("key"))
	m.Write([]byte("abc"))
	if env["hmac"] != hex.EncodeToString(m.Sum(nil)) {
		t.Fatalf("hmac=%v", env["hmac"])
	}
	if env["b64"] != "YWJj" {
		t.Fatalf("base64=%v", env["b64"])
	}
}

func TestSecToMsAndCapabilityInference(t *testing.T) {
	v, err := ApplyTransform(float64(1.234), Transform{Name: "sec_to_ms"}, nil)
	if err != nil || v != int64(1234) {
		t.Fatalf("sec_to_ms=%v err=%v", v, err)
	}
	r := Rule{Search: []Step{{}}, Lyrics: []Step{{}}, AllowedHosts: []string{"*.archive.org", "archive.org", "musicbrainz.org"}}
	r.Search = append(r.Search, Step{})
	// One search and lyrics are enough for legacy inference.
	r.Search = []Step{{}}
	if got := strings.Join(r.EffectiveCapabilities(), ","); got != "tags,cover,lyrics" {
		t.Fatalf("inferred capabilities=%s", got)
	}
	r.Capabilities = []string{"tags"}
	if got := strings.Join(r.EffectiveCapabilities(), ","); got != "tags" {
		t.Fatalf("explicit capabilities=%s", got)
	}
	if !r.hostAllowed("ia1.us.archive.org") || !r.hostAllowed("archive.org") || r.hostAllowed("evilarchive.org") {
		t.Fatal("wildcard host matching wrong")
	}
}
