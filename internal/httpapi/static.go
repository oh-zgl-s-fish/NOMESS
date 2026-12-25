package httpapi

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"lyra/internal/catalog"
	"lyra/internal/prefs"
)

// serveStatic is the public static shell. It is intentionally the only
// unauthenticated non-API surface: HTML/CSS/JS assets only, never library
// files, covers, lyrics, rule text, or tokens.
func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	webRoot, err := filepath.Abs(s.webDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	urlPath := r.URL.Path
	if urlPath == "" {
		urlPath = "/"
	}
	clean := path.Clean("/" + strings.TrimPrefix(urlPath, "/"))
	if clean == "/api" || strings.HasPrefix(clean, "/api/") {
		writeErr(w, http.StatusNotFound, "not_found", "unknown API endpoint")
		return
	}
	if strings.HasPrefix(clean, "/assets/") {
		s.serveStaticFile(w, r, webRoot, clean)
		return
	}
	candidate := filepath.Join(webRoot, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
	if clean != "/" && withinDir(webRoot, candidate) {
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			if clean == "/index.html" {
				s.serveIndex(w, r, candidate)
				return
			}
			s.serveStaticFile(w, r, webRoot, clean)
			return
		}
	}
	s.serveIndex(w, r, filepath.Join(webRoot, "index.html"))
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request, index string) {
	raw, err := os.ReadFile(index)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("NOMESS web UI is not installed (missing index.html in web_dir)\n"))
		return
	}
	nonce, err := randToken(16)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "nonce_failed", "could not generate CSP nonce")
		return
	}
	profileID, data, asset := s.shellTheme(r)
	boot := prefs.BuildThemeBootstrap(data, profileID, asset)
	out := injectThemeHTML(raw, boot, nonce)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// The shell is dynamic per session/profile cookie. Never revalidate it with
	// a 304 or reuse a previous injection: browsers may send If-Modified-Since
	// after a profile switch, and a 304 would retain the old data-profile-id.
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	w.Header().Set("Vary", "Cookie")
	w.Header().Set("Content-Security-Policy", shellCSP(nonce))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(out)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(out)
	}
}

// shellTheme selects the default for a public/unauthenticated request, and the
// authenticated browser's valid profile cookie otherwise. The profile cookie
// alone is never authentication. A damaged stored profile falls back to the
// built-in default instead of blocking the login/shell.
func (s *Server) shellTheme(r *http.Request) (int64, prefs.Data, *catalog.ProfileAsset) {
	ctx := r.Context()
	authed := false
	if c, err := r.Cookie(s.sessions.name); err == nil {
		_, authed = s.sessions.get(c.Value)
	}
	var p catalog.Profile
	var d prefs.Data
	var err error
	if authed {
		p, d, err = s.prefs.Active(ctx, profileCookieID(r))
	} else {
		p, d, err = s.prefs.Active(ctx, 0)
	}
	if err != nil {
		return 0, prefs.DefaultData(), nil
	}
	var asset *catalog.ProfileAsset
	if d.Theme.Background.Type == "image" {
		if a, aerr := s.Store.GetProfileAsset(ctx, p.ID, "background"); aerr == nil {
			asset = &a
		}
	}
	return p.ID, d, asset
}

func shellCSP(nonce string) string {
	return fmt.Sprintf("default-src 'self'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; img-src 'self' data: blob: https: http:; font-src 'self'; connect-src 'self'; script-src 'self' 'nonce-%s'; style-src 'self' 'nonce-%s'; style-src-attr 'unsafe-inline'; form-action 'self'", nonce, nonce)
}

var htmlOpenRe = regexp.MustCompile(`(?is)<html\b[^>]*>`)
var htmlAttrRe = regexp.MustCompile(`(?i)\s+(?:data-theme|data-theme-mode|data-density|data-radius|data-profile-id|data-bigscreen|data-bg-kind|data-bg-mode|data-glass-targets)\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)

func injectThemeHTML(raw []byte, boot prefs.ThemeBootstrap, nonce string) []byte {
	doc := string(raw)
	if loc := htmlOpenRe.FindStringIndex(doc); loc != nil {
		tag := doc[loc[0]:loc[1]]
		tag = htmlAttrRe.ReplaceAllString(tag, "")
		if strings.HasSuffix(tag, ">") {
			var attrs strings.Builder
			for _, key := range []string{"data-theme", "data-theme-mode", "data-density", "data-radius", "data-profile-id", "data-bigscreen", "data-bg-kind", "data-bg-mode", "data-glass-targets"} {
				fmt.Fprintf(&attrs, ` %s="%s"`, key, html.EscapeString(boot.HTMLAttrs[key]))
			}
			tag = strings.TrimSuffix(tag, ">") + attrs.String() + ">"
			doc = doc[:loc[0]] + tag + doc[loc[1]:]
		}
	}
	inject := prefs.SafeThemeStyle(boot, nonce) + prefs.SafeThemeBootScript(boot, nonce)
	lower := strings.ToLower(doc)
	if idx := strings.Index(lower, "</head>"); idx >= 0 {
		doc = doc[:idx] + inject + doc[idx:]
	} else if idx := strings.Index(lower, "<head>"); idx >= 0 {
		doc = doc[:idx+6] + inject + doc[idx+6:]
	}
	return []byte(doc)
}

func (s *Server) serveStaticFile(w http.ResponseWriter, r *http.Request, webRoot, clean string) {
	candidate := filepath.Join(webRoot, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
	if !withinDir(webRoot, candidate) {
		http.NotFound(w, r)
		return
	}
	real, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !withinDir(webRoot, real) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(real)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.HasPrefix(clean, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	http.ServeContent(w, r, filepath.Base(real), st.ModTime(), f)
}

func withinDir(root, p string) bool {
	root = filepath.Clean(root)
	p = filepath.Clean(p)
	return p == root || strings.HasPrefix(p, root+string(filepath.Separator))
}
