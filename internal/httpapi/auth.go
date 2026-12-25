package httpapi

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// EnsureTokenFile creates the single random login token with mode 0600 and
// refuses to invent a default. An existing file's mode is tightened to 0600.
func EnsureTokenFile(path string) (string, error) {
	if path == "" {
		return "", errors.New("token file path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	if b, err := os.ReadFile(path); err == nil {
		tok := strings.TrimSpace(string(b))
		if tok == "" {
			return "", errors.New("token file exists but is empty; remove it or write a strong token")
		}
		_ = os.Chmod(path, 0o600)
		return tok, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(raw[:])
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			b, rerr := os.ReadFile(path)
			if rerr != nil {
				return "", rerr
			}
			return strings.TrimSpace(string(b)), nil
		}
		return "", err
	}
	if _, err := f.WriteString(tok + "\n"); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	return tok, nil
}

type session struct {
	CSRF    string
	Expires time.Time
}

const sessionCookieVersion = "lyra-session-v1"

// sessionManager keeps the login state in a signed, expiring cookie. There is
// no in-memory or database session table: a serve restart must not log the
// user out. The signing key is derived from the rotating access token, so
// replacing the token revokes every previously issued cookie.
type sessionManager struct {
	tokenFile string
	name      string
	ttl       time.Duration
}

func newSessionManager(tokenFile, listen string, ttl time.Duration) *sessionManager {
	name := "lyra_session"
	// Cookies are scoped by host, not port. Multiple NOMESS instances on one host
	// need distinct names or they overwrite each other's login state.
	if _, port, err := net.SplitHostPort(listen); err == nil && port != "" {
		name += "_" + port
	}
	return &sessionManager{tokenFile: tokenFile, name: name, ttl: ttl}
}

func randToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (m *sessionManager) token() (string, error) {
	b, err := os.ReadFile(m.tokenFile)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(b))
	if token == "" {
		return "", errors.New("access token is empty")
	}
	return token, nil
}

func sessionKey(token string) []byte {
	sum := sha256.Sum256([]byte(sessionCookieVersion + "\x00" + token))
	return sum[:]
}

type sessionClaims struct {
	CSRF    string `json:"c"`
	Expires int64  `json:"e"`
}

func (m *sessionManager) encode(s session, token string) (string, error) {
	payload, err := json.Marshal(sessionClaims{CSRF: s.CSRF, Expires: s.Expires.Unix()})
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, sessionKey(token))
	_, _ = mac.Write([]byte(sessionCookieVersion + "." + body))
	return sessionCookieVersion + "." + body + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (m *sessionManager) decode(value, token string) (session, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 3 || parts[0] != sessionCookieVersion {
		return session{}, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return session{}, false
	}
	mac := hmac.New(sha256.New, sessionKey(token))
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return session{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return session{}, false
	}
	var claims sessionClaims
	if err := json.Unmarshal(payload, &claims); err != nil || claims.CSRF == "" || claims.Expires <= 0 {
		return session{}, false
	}
	return session{CSRF: claims.CSRF, Expires: time.Unix(claims.Expires, 0)}, true
}

func (m *sessionManager) create() (id string, s session, err error) {
	token, err := m.token()
	if err != nil {
		return "", session{}, err
	}
	csrf, err := randToken(32)
	if err != nil {
		return "", session{}, err
	}
	s = session{CSRF: csrf, Expires: time.Now().Add(m.ttl)}
	id, err = m.encode(s, token)
	return id, s, err
}

func (m *sessionManager) get(id string) (session, bool) {
	if id == "" {
		return session{}, false
	}
	token, err := m.token()
	if err != nil {
		return session{}, false
	}
	s, ok := m.decode(id, token)
	if !ok || time.Now().After(s.Expires) {
		return session{}, false
	}
	return s, true
}

// needsRefresh implements a sliding window: an actively used browser renews
// its cookie before the last half of the configured lifetime is reached.
func (m *sessionManager) needsRefresh(s session) bool {
	remaining := time.Until(s.Expires)
	return remaining > 0 && remaining < m.ttl/2
}

func (m *sessionManager) refresh(s session) (string, session, error) {
	token, err := m.token()
	if err != nil {
		return "", session{}, err
	}
	s.Expires = time.Now().Add(m.ttl)
	id, err := m.encode(s, token)
	return id, s, err
}

// delete is intentionally a no-op: session state lives only in the signed
// cookie, which the logout handler clears. Token rotation revokes all cookies.
func (m *sessionManager) delete(string) {}

type ipFail struct {
	fails      int
	blockUntil time.Time
}

type loginGuard struct {
	mu          sync.Mutex
	byIP        map[string]*ipFail
	globalFails int
	globalUntil time.Time
}

func newLoginGuard() *loginGuard { return &loginGuard{byIP: map[string]*ipFail{}} }

func (g *loginGuard) retryAfter(ip string) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if now.Before(g.globalUntil) {
		return g.globalUntil.Sub(now)
	}
	if f := g.byIP[ip]; f != nil && now.Before(f.blockUntil) {
		return f.blockUntil.Sub(now)
	}
	return 0
}

func (g *loginGuard) fail(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	f := g.byIP[ip]
	if f == nil {
		f = &ipFail{}
		g.byIP[ip] = f
	}
	f.fails++
	if f.fails >= 3 {
		// 2s, 4s, 8s ... capped at 5 minutes.
		shift := f.fails - 3
		if shift > 8 {
			shift = 8
		}
		d := time.Duration(1<<shift) * 2 * time.Second
		if d > 5*time.Minute {
			d = 5 * time.Minute
		}
		f.blockUntil = now.Add(d)
	}
	g.globalFails++
	if g.globalFails >= 25 {
		g.globalUntil = now.Add(time.Minute)
		g.globalFails = 0
	}
	// Bound memory if many addresses attack: old entries expire naturally but
	// a tiny cap protects the long-lived process.
	if len(g.byIP) > 4096 {
		for k, v := range g.byIP {
			if now.After(v.blockUntil) && now.Sub(v.blockUntil) > time.Hour {
				delete(g.byIP, k)
			}
		}
	}
}

func (g *loginGuard) success(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.byIP, ip)
	g.globalFails = 0
	g.globalUntil = time.Time{}
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
