package providers

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"lyra/internal/catalog"
)

// Request is the rule engine's transport-neutral request.
type Request struct {
	Name       string
	Method     string
	URL        string
	Query      url.Values
	Headers    http.Header
	Body       []byte
	Mode       string // json | text | bytes
	MaxBytes   int64
	Timeout    time.Duration
	CacheTTL   time.Duration
	NoCache    bool
	Annotation string
}

type Response struct {
	Status   int
	Header   http.Header
	Body     []byte
	URL      string
	Cached   bool
	FromRule bool
}

type Doer interface {
	Do(ctx context.Context, req *Request) (*Response, error)
}

// Limiter is a token-bucket-ish scheduler that spaces request starts. One
// instance is shared globally so 1 global RPS is enforced across providers.
type Limiter struct {
	mu       sync.Mutex
	next     time.Time
	interval time.Duration
}

func NewLimiter(rps float64) *Limiter {
	if rps <= 0 {
		rps = 1
	}
	return &Limiter{interval: time.Duration(float64(time.Second) / rps)}
}

func (l *Limiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	if l.next.Before(now) {
		l.next = now
	}
	wait := l.next.Sub(now)
	l.next = l.next.Add(l.interval)
	l.mu.Unlock()
	if wait <= 0 {
		return nil
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Budget is a run-wide request budget shared by all provider clients.
type Budget struct {
	mu   sync.Mutex
	left int
}

func NewBudget(n int) *Budget { return &Budget{left: n} }
func (b *Budget) Left() int {
	if b == nil || b.left < 0 {
		return 1 << 30
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.left
}

func (b *Budget) Take() bool {
	if b == nil || b.left < 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.left <= 0 {
		return false
	}
	b.left--
	return true
}

// Options configures one provider's HTTP client. Everything site-specific is
// supplied by YAML; this package knows no host, path, or field name.
type Options struct {
	Provider              string
	RuleSHA               string
	RulePath              string
	AllowedHosts          []string
	Headers               http.Header
	Cookie                string
	ProxyURL              string
	RatePerSec            float64
	GlobalLimiter         *Limiter
	JSONMaxBytes          int64
	AssetMaxBytes         int64
	DefaultTimeout        time.Duration
	RequestLimit          int
	Budget                *Budget
	Store                 *catalog.Store
	CacheDir              string
	CacheMaxBytes         int64
	BreakerFailures       int
	BreakerCooldown       time.Duration
	Enabled               bool
	InitialRequests       int
	InitialErrors         int
	InitialSchema         int
	InitialLastOKNS       int64
	InitialLastError      string
	InitialConsecutive    int
	InitialBreakerUntilNS int64
}

type HTTPClient struct {
	opt       Options
	allowed   map[string]bool
	wildcards []string
	http      *http.Client
	rate      *Limiter
	global    *Limiter

	mu           sync.Mutex
	requests     int
	errors       int
	schemaErrors int
	consecutive  int
	breakerUntil time.Time
	lastError    string
	lastOK       time.Time
	cacheBytes   int64
}

func NewHTTPClient(opt Options) (*HTTPClient, error) {
	if opt.Provider == "" {
		return nil, errors.New("provider is empty")
	}
	if len(opt.AllowedHosts) == 0 {
		return nil, fmt.Errorf("provider %s: allowed_hosts is empty", opt.Provider)
	}
	allowed := map[string]bool{}
	var wildcards []string
	for _, h := range opt.AllowedHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" || strings.ContainsAny(h, " /") || strings.Contains(h, "://") {
			return nil, fmt.Errorf("provider %s: invalid allowed host %q", opt.Provider, h)
		}
		if strings.HasPrefix(h, "*.") {
			rest := h[2:]
			if rest == "" || strings.Contains(rest, "*") || rest == "." {
				return nil, fmt.Errorf("provider %s: invalid allowed host %q", opt.Provider, h)
			}
			wildcards = append(wildcards, h)
			continue
		}
		if strings.Contains(h, "*") {
			return nil, fmt.Errorf("provider %s: invalid allowed host %q", opt.Provider, h)
		}
		allowed[h] = true
	}
	if opt.DefaultTimeout <= 0 {
		opt.DefaultTimeout = 15 * time.Second
	}
	if opt.BreakerFailures <= 0 {
		opt.BreakerFailures = 5
	}
	if opt.BreakerCooldown <= 0 {
		opt.BreakerCooldown = 15 * time.Minute
	}
	if opt.RatePerSec <= 0 {
		opt.RatePerSec = 1
	}
	tr := &http.Transport{
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        8,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	if strings.TrimSpace(opt.ProxyURL) != "" {
		pu, err := url.Parse(opt.ProxyURL)
		if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") || pu.Host == "" {
			return nil, fmt.Errorf("provider %s: invalid proxy URL", opt.Provider)
		}
		tr.Proxy = http.ProxyURL(pu)
	}
	c := &HTTPClient{
		opt: opt, allowed: allowed, wildcards: wildcards, rate: NewLimiter(opt.RatePerSec), global: opt.GlobalLimiter,
		requests: opt.InitialRequests, errors: opt.InitialErrors, schemaErrors: opt.InitialSchema,
		lastError: opt.InitialLastError, consecutive: opt.InitialConsecutive,
	}
	if opt.InitialLastOKNS > 0 {
		c.lastOK = time.Unix(0, opt.InitialLastOKNS)
	}
	if opt.InitialBreakerUntilNS > 0 {
		c.breakerUntil = time.Unix(0, opt.InitialBreakerUntilNS)
	}
	c.http = &http.Client{Transport: tr, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("too many redirects")
		}
		if !c.HostAllowed(req.URL) {
			return &url.Error{Op: "redirect", URL: req.URL.String(), Err: errors.New("redirect target is not in allowed_hosts")}
		}
		return nil
	}}
	return c, nil
}

func (c *HTTPClient) HostAllowed(u *url.URL) bool {
	if u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if c.allowed[host] {
		return true
	}
	for _, w := range c.wildcards {
		base := w[2:]
		if strings.HasSuffix(host, "."+base) && host != base {
			return true
		}
	}
	return false
}

func (c *HTTPClient) checkBreaker() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.breakerUntil) {
		return &Error{Class: ClassBlocked, Provider: c.opt.Provider, Message: "breaker open; provider paused for this run"}
	}
	if c.opt.RequestLimit > 0 && c.requests >= c.opt.RequestLimit {
		return &Error{Class: ClassBlocked, Provider: c.opt.Provider, Message: "request budget exhausted"}
	}
	return nil
}

// Do validates the request host, enforces rate/budget/breaker, fetches with a
// size cap, and returns non-2xx as classified errors (never as "no result").
func (c *HTTPClient) Do(ctx context.Context, req *Request) (*Response, error) {
	if req == nil {
		return nil, errors.New("nil request")
	}
	u, err := url.Parse(req.URL)
	if err != nil {
		return nil, &Error{Class: ClassNotAllowed, Provider: c.opt.Provider, Message: "invalid request URL"}
	}
	if len(req.Query) > 0 {
		q := u.Query()
		for k, vs := range req.Query {
			q.Del(k)
			for _, v := range vs {
				q.Add(k, v)
			}
		}
		u.RawQuery = q.Encode()
	}
	if !c.HostAllowed(u) {
		return nil, &Error{Class: ClassNotAllowed, Provider: c.opt.Provider, Message: "host is not in allowed_hosts: " + u.Hostname()}
	}
	if err := c.checkBreaker(); err != nil {
		return nil, err
	}
	if c.opt.Budget != nil && !c.opt.Budget.Take() {
		return nil, &Error{Class: ClassBlocked, Provider: c.opt.Provider, Message: "run request budget exhausted"}
	}
	if req.Method == "" {
		req.Method = http.MethodGet
	}
	maxBytes := req.MaxBytes
	if maxBytes <= 0 {
		switch req.Mode {
		case "bytes":
			maxBytes = c.opt.AssetMaxBytes
		default:
			maxBytes = c.opt.JSONMaxBytes
		}
	}
	if maxBytes <= 0 {
		maxBytes = 2 << 20
	}
	if req.Timeout <= 0 {
		req.Timeout = c.opt.DefaultTimeout
	}
	if c.global != nil {
		if err := c.global.Wait(ctx); err != nil {
			return nil, err
		}
	}
	if err := c.rate.Wait(ctx); err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.requests++
	c.mu.Unlock()

	cacheKey := ""
	if req.Method == http.MethodGet && !req.NoCache && req.CacheTTL > 0 && c.opt.Store != nil {
		cacheKey = cacheKeyFor(c.opt.Provider, u.String())
		if bodyPath, _, ok, err := c.opt.Store.GetProviderCache(ctx, cacheKey, time.Now().UnixNano()); err == nil && ok {
			if b, err := os.ReadFile(bodyPath); err == nil {
				resp := &Response{Status: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: b, URL: u.String(), Cached: true}
				if c.opt.Provider != "" {
					c.recordOK()
				}
				return resp, nil
			}
		}
	}

	ctx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()
	hreq, err := http.NewRequestWithContext(ctx, req.Method, u.String(), nil)
	if err != nil {
		return nil, &Error{Class: ClassNetwork, Provider: c.opt.Provider, Message: "build request"}
	}
	if len(req.Body) > 0 {
		hreq.Body = io.NopCloser(strings.NewReader(string(req.Body)))
		hreq.ContentLength = int64(len(req.Body))
	}
	for k, vs := range c.opt.Headers {
		for _, v := range vs {
			hreq.Header.Add(k, v)
		}
	}
	if c.opt.Cookie != "" {
		hreq.Header.Set("Cookie", c.opt.Cookie)
	}
	for k, vs := range req.Headers {
		hreq.Header.Del(k)
		for _, v := range vs {
			hreq.Header.Add(k, v)
		}
	}
	resp, err := c.http.Do(hreq)
	if err != nil {
		var ue *url.Error
		class := ClassNetwork
		if errors.As(err, &ue) && strings.Contains(ue.Err.Error(), "allowed_hosts") {
			class = ClassNotAllowed
		}
		c.recordFailure(class, err.Error())
		return nil, &Error{Class: class, Provider: c.opt.Provider, Message: err.Error()}
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, maxBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		c.recordFailure(ClassNetwork, "read response")
		return nil, &Error{Class: ClassNetwork, Provider: c.opt.Provider, Message: "read response"}
	}
	if int64(len(body)) > maxBytes {
		c.recordFailure(ClassSchema, "response exceeds size limit")
		return nil, &Error{Class: ClassSchema, Provider: c.opt.Provider, Message: "response exceeds size limit"}
	}
	if resp.StatusCode == 429 || resp.StatusCode == 403 || resp.StatusCode >= 500 {
		ra := parseRetryAfter(resp.Header.Get("Retry-After"))
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		c.recordFailure(ClassBlocked, msg)
		if ra > 0 {
			c.mu.Lock()
			until := time.Now().Add(ra)
			if until.After(c.breakerUntil) {
				c.breakerUntil = until
			}
			c.mu.Unlock()
		}
		return nil, &Error{Class: ClassBlocked, Provider: c.opt.Provider, Message: msg, HTTPStatus: resp.StatusCode, RetryAfter: ra}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		c.recordFailure(ClassBlocked, msg)
		return nil, &Error{Class: ClassBlocked, Provider: c.opt.Provider, Message: msg, HTTPStatus: resp.StatusCode}
	}
	out := &Response{Status: resp.StatusCode, Header: resp.Header.Clone(), Body: body, URL: resp.Request.URL.String()}
	if cacheKey != "" {
		c.putCache(ctx, cacheKey, out, req.CacheTTL)
	}
	c.recordOK()
	return out, nil
}

func cacheKeyFor(provider, rawurl string) string {
	h := sha256.Sum256([]byte(provider + "\n" + rawurl))
	return "v1:" + hex.EncodeToString(h[:])
}

func (c *HTTPClient) putCache(ctx context.Context, key string, resp *Response, ttl time.Duration) {
	if c.opt.Store == nil || c.opt.CacheDir == "" {
		return
	}
	dir := filepath.Join(c.opt.CacheDir, c.opt.Provider)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	h := sha256.Sum256(resp.Body)
	name := hex.EncodeToString(h[:]) + ".body"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, resp.Body, 0o600); err != nil {
		return
	}
	now := time.Now()
	_ = c.opt.Store.PutProviderCache(ctx, key, c.opt.Provider, resp.Header.Get("ETag"), path, now.UnixNano(), now.Add(ttl).UnixNano())
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if n, err := strconv.Atoi(v); err == nil {
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func (c *HTTPClient) recordOK() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.consecutive = 0
	c.lastOK = time.Now()
	c.breakerUntil = time.Time{}
}

// RecordFailure is called by the rule engine for API-level classifications
// returned inside HTTP 200 (schema_error, risk_control, header_error, ...).
func (c *HTTPClient) RecordFailure(class ErrorClass) {
	c.recordFailure(class, string(class))
}

func (c *HTTPClient) recordFailure(class ErrorClass, msg string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errors++
	if class == ClassSchema || class == ClassRule {
		c.schemaErrors++
	}
	c.consecutive++
	c.lastError = msg
	if c.consecutive >= c.opt.BreakerFailures {
		c.breakerUntil = time.Now().Add(c.opt.BreakerCooldown)
	}
}

// Snapshot returns current health for persistence/UI.
func (c *HTTPClient) Snapshot() catalog.ProviderHealth {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := "ok"
	if c.consecutive > 0 {
		st = "degraded"
	}
	if c.schemaErrors > 0 && c.consecutive > 0 && c.lastError == string(ClassSchema) {
		st = "schema_error"
	}
	if time.Now().Before(c.breakerUntil) {
		st = "degraded"
	}
	return catalog.ProviderHealth{
		Provider: c.opt.Provider, Enabled: c.opt.Enabled, RuleSHA: c.opt.RuleSHA, RulePath: c.opt.RulePath,
		Status: st, LastRunNS: time.Now().UnixNano(), LastOKNS: unixNano(c.lastOK),
		LastError: c.lastError, ConsecutiveFailures: int64(c.consecutive), BreakerUntilNS: unixNano(c.breakerUntil),
		Requests: int64(c.requests), Errors: int64(c.errors), SchemaErrors: int64(c.schemaErrors),
	}
}

func unixNano(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}

// BudgetRemaining reports how many network requests remain in this run.
func (c *HTTPClient) BudgetRemaining() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.opt.RequestLimit <= 0 {
		return 1 << 30
	}
	return c.opt.RequestLimit - c.requests
}
