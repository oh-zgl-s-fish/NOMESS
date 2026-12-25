package providers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func newClient(t *testing.T, allowed ...string) *HTTPClient {
	t.Helper()
	c, err := NewHTTPClient(Options{
		Provider: "test", AllowedHosts: allowed, RatePerSec: 100,
		GlobalLimiter: NewLimiter(1000), JSONMaxBytes: 1 << 20, AssetMaxBytes: 1 << 20,
		DefaultTimeout: 2 * time.Second, BreakerFailures: 5, BreakerCooldown: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAllowedHostsAndRedirectLimit(t *testing.T) {
	var hits int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer target.Close()
	c := newClient(t, "127.0.0.1")
	if _, err := c.Do(context.Background(), &Request{URL: target.URL}); err != nil {
		t.Fatalf("allowed request failed: %v", err)
	}
	// A host not in allowed_hosts is rejected before any network I/O.
	denied := newClient(t, "example.invalid")
	_, err := denied.Do(context.Background(), &Request{URL: target.URL})
	var pe *Error
	if !errors.As(err, &pe) || pe.Class != ClassNotAllowed {
		t.Fatalf("expected not_allowed, got %v", err)
	}
	// Redirect target must also be in allowed_hosts: the second server is
	// addressed as localhost while only 127.0.0.1 is allowed.
	var redirectHits int32
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&redirectHits, 1)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer second.Close()
	// Derive the port from the httptest URL and switch only the hostname.
	req, _ := http.NewRequest("GET", second.URL, nil)
	loc := "http://localhost:" + req.URL.Port() + "/"
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, loc, http.StatusFound)
	}))
	defer first.Close()
	_, err = c.Do(context.Background(), &Request{URL: first.URL})
	if err == nil {
		t.Fatal("redirect to disallowed host succeeded")
	}
	if atomic.LoadInt32(&redirectHits) != 0 {
		t.Fatal("request followed a redirect to a disallowed host")
	}
}

func TestResponseSizeLimit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":"` + string(make([]byte, 4096)) + `"}`))
	}))
	defer ts.Close()
	c := newClient(t, "127.0.0.1")
	_, err := c.Do(context.Background(), &Request{URL: ts.URL, MaxBytes: 128})
	var pe *Error
	if !errors.As(err, &pe) || pe.Class != ClassSchema {
		t.Fatalf("expected schema (size) error, got %v", err)
	}
}

func TestSharedBudgetAndRetryAfterBreaker(t *testing.T) {
	var calls int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.URL.Path == "/limited" {
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()
	budget := NewBudget(1)
	c := newClient(t, "127.0.0.1")
	// Re-create with the shared budget.
	c, _ = NewHTTPClient(Options{Provider: "test", AllowedHosts: []string{"127.0.0.1"}, RatePerSec: 100,
		GlobalLimiter: NewLimiter(1000), JSONMaxBytes: 1 << 20, AssetMaxBytes: 1 << 20, DefaultTimeout: 2 * time.Second,
		Budget: budget, BreakerFailures: 5, BreakerCooldown: time.Minute})
	if _, err := c.Do(context.Background(), &Request{URL: ts.URL + "/ok"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(context.Background(), &Request{URL: ts.URL + "/ok"}); err == nil {
		t.Fatal("second request bypassed exhausted shared budget")
	}
	// Retry-After opens the breaker so the next call does not hit the server.
	c2, _ := NewHTTPClient(Options{Provider: "test2", AllowedHosts: []string{"127.0.0.1"}, RatePerSec: 100,
		GlobalLimiter: NewLimiter(1000), JSONMaxBytes: 1 << 20, AssetMaxBytes: 1 << 20, DefaultTimeout: 2 * time.Second,
		BreakerFailures: 5, BreakerCooldown: time.Minute})
	before := atomic.LoadInt32(&calls)
	if _, err := c2.Do(context.Background(), &Request{URL: ts.URL + "/limited"}); err == nil {
		t.Fatal("expected 429 error")
	}
	if _, err := c2.Do(context.Background(), &Request{URL: ts.URL + "/ok"}); err == nil {
		t.Fatal("breaker did not pause provider after Retry-After")
	}
	if atomic.LoadInt32(&calls) != before+1 {
		t.Fatalf("breaker made an extra network call: before=%d after=%d", before, atomic.LoadInt32(&calls))
	}
}

func TestAllowedHostWildcardMatchesSubdomainOnly(t *testing.T) {
	c := newClient(t, "archive.org", "*.archive.org")
	for _, u := range []string{
		"https://archive.org/download/x",
		"https://ia800.us.archive.org/x",
		"https://ia1.archive.org/x",
	} {
		if !c.HostAllowed(mustURL(t, u)) {
			t.Fatalf("allowed host rejected %s", u)
		}
	}
	for _, u := range []string{"https://evilarchive.org/x", "https://evil.archive.org.example/x", "https://archive.org.evil/x"} {
		if c.HostAllowed(mustURL(t, u)) {
			t.Fatalf("unexpected wildcard match %s", u)
		}
	}
	if _, err := NewHTTPClient(Options{Provider: "bad", AllowedHosts: []string{"*"}, RatePerSec: 1}); err == nil {
		t.Fatal("bare wildcard accepted")
	}
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
