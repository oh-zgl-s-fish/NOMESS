package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func loginAndCookie(t *testing.T, f *apiFixture) *http.Cookie {
	t.Helper()
	resp, body := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("login status=%d body=%s", resp.StatusCode, body)
	}
	u, _ := url.Parse(f.http.URL)
	var found *http.Cookie
	for _, c := range f.client.Jar.Cookies(u) {
		if c.Name == f.server.sessions.name {
			found = c
		}
	}
	if found == nil {
		t.Fatalf("login did not set %s", f.server.sessions.name)
	}
	return found
}

func TestSessionCookieIsPersistentSignedAndSurvivesRestart(t *testing.T) {
	f := newAPIFixture(t)
	c := loginAndCookie(t, f)
	if c.Value == f.token || strings.Contains(c.Value, f.token) {
		t.Fatal("session cookie must not contain the access token")
	}
	// The cookie is persistent and scoped to this instance (same host does not
	// mean same port). The browser has no way to read it from JS.
	resp, _ := request(t, f.client, "POST", f.http.URL+"/api/login", map[string]any{"token": f.token}, nil)
	set := resp.Header.Get("Set-Cookie")
	for _, want := range []string{"lyra_session_61280=", "HttpOnly", "SameSite=Strict", "Max-Age=" + strconv.Itoa(8760*3600)} {
		if !strings.Contains(set, want) {
			t.Fatalf("Set-Cookie %q missing %q", set, want)
		}
	}

	// A fresh server process (new session manager, same token file) must accept
	// the signed cookie without touching any in-memory session map.
	srv2, err := New(f.cfg, f.store, "", "test-version")
	if err != nil {
		t.Fatal(err)
	}
	srv2.LaunchWorker = func() bool { return false }
	ts2 := httptest.NewServer(srv2)
	defer ts2.Close()
	req, _ := http.NewRequest("GET", ts2.URL+"/api/session", nil)
	req.Header.Set("Cookie", c.Name+"="+c.Value)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if resp2.StatusCode != 200 || !strings.Contains(string(body2), `"authenticated":true`) {
		t.Fatalf("cookie after restart status=%d body=%s", resp2.StatusCode, body2)
	}
}

func TestSessionCookieTamperExpiryAndTokenRotation(t *testing.T) {
	f := newAPIFixture(t)
	c := loginAndCookie(t, f)
	// Tampering with the signed payload is rejected.
	req, _ := http.NewRequest("GET", f.http.URL+"/api/stats", nil)
	req.Header.Set("Cookie", c.Name+"="+c.Value+"x")
	resp, err := f.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("tampered cookie status=%d", resp.StatusCode)
	}

	// Expired claims are rejected even with a valid signature.
	m := f.server.sessions
	token, err := m.token()
	if err != nil {
		t.Fatal(err)
	}
	expired, err := m.encode(session{CSRF: "csrf", Expires: time.Now().Add(-time.Minute)}, token)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.get(expired); ok {
		t.Fatal("expired signed session accepted")
	}

	// Rotating the token changes the HMAC key and revokes old cookies.
	if err := os.WriteFile(f.cfg.Server.TokenFile, []byte(strings.Repeat("f", 64)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	req, _ = http.NewRequest("GET", f.http.URL+"/api/stats", nil)
	req.Header.Set("Cookie", c.Name+"="+c.Value)
	resp, err = f.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cookie after token rotation status=%d", resp.StatusCode)
	}
}

func TestSessionManagerCookieNameIsInstanceScoped(t *testing.T) {
	a := newSessionManager("token", "127.0.0.1:61280", time.Hour)
	b := newSessionManager("token", "127.0.0.1:61281", time.Hour)
	if a.name == b.name {
		t.Fatalf("same cookie name for two ports: %s", a.name)
	}
}

func TestSessionSlidingRenewal(t *testing.T) {
	m := newSessionManager("token", "127.0.0.1:61280", time.Hour)
	now := time.Now()
	fresh := session{CSRF: "c", Expires: now.Add(55 * time.Minute)}
	if m.needsRefresh(fresh) {
		t.Fatal("fresh session should not renew yet")
	}
	near := session{CSRF: "c", Expires: now.Add(20 * time.Minute)}
	if !m.needsRefresh(near) {
		t.Fatal("session near expiry should renew")
	}
}
