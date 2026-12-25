// Package httpapi exposes the authenticated REST API and the public static SPA
// shell. It never writes library files: write endpoints validate and enqueue,
// then a worker process performs the actual backup/temp/verify transaction.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/notice"
	"lyra/internal/prefs"
	"lyra/internal/scanner"
	"lyra/internal/writer"
)

type Server struct {
	Cfg        config.Config
	Store      *catalog.Store
	ConfigPath string
	Version    string

	workerExe    string
	workerAvail  bool
	LaunchWorker func() bool // tests may override; nil uses exec self
	mux          *http.ServeMux
	sessions     *sessionManager
	login        *loginGuard
	webDir       string
	prefs        *prefs.Manager
	mu           sync.Mutex
}

func New(cfg config.Config, store *catalog.Store, configPath, version string) (*Server, error) {
	if err := os.MkdirAll(cfg.Server.DataDir, 0o700); err != nil {
		return nil, err
	}
	// First-run token generation is a local, file-mode-0600 operation. It does
	// not create any default password or account.
	if _, err := EnsureTokenFile(cfg.Server.TokenFile); err != nil {
		return nil, fmt.Errorf("token file: %w", err)
	}
	exe, _ := os.Executable()
	base := strings.ToLower(filepath.Base(exe))
	avail := exe != "" && !strings.Contains(base, ".test")
	webDir := cfg.Server.WebDir
	if webDir == "" {
		webDir = "web"
	}
	s := &Server{
		Cfg: cfg, Store: store, ConfigPath: configPath, Version: version,
		workerExe: exe, workerAvail: avail, sessions: newSessionManager(cfg.Server.TokenFile, cfg.Server.Listen, cfg.SessionTTL()),
		login: newLoginGuard(), webDir: webDir,
	}
	s.prefs = prefs.NewManager(store, cfg.Server.DataDir)
	if _, err := s.prefs.EnsureDefault(context.Background()); err != nil {
		return nil, fmt.Errorf("ensure default profile: %w", err)
	}
	s.mux = http.NewServeMux()
	s.routes()
	return s, nil
}

func (s *Server) WorkerAvailable() bool { return s.workerAvail }

func (s *Server) writable() bool {
	if !s.workerAvail || len(s.Cfg.Library.Roots) == 0 {
		return false
	}
	for _, root := range s.Cfg.Library.Roots {
		if err := unix.Access(root, unix.W_OK); err != nil {
			return false
		}
	}
	return true
}

func (s *Server) noticeAck(ctx context.Context) bool {
	_, _, _, _, ok, err := s.Store.NoticeAck(ctx)
	return err == nil && ok
}

// ServeHTTP routes /api/* to the JSON mux and everything else to the public
// static shell. Unknown /api paths never fall through to the SPA.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Cache-Control", "no-store")
		s.mux.ServeHTTP(w, r)
		return
	}
	s.serveStatic(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/session", s.handleSession)
	s.mux.HandleFunc("POST /api/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/logout", s.auth(s.handleLogout))

	s.mux.HandleFunc("GET /api/notice", s.auth(s.handleNotice))
	s.mux.HandleFunc("POST /api/notice/accept", s.auth(s.handleNoticeAccept))
	s.mux.HandleFunc("GET /api/stats", s.auth(s.handleStats))

	s.mux.HandleFunc("GET /api/tracks", s.auth(s.handleTracks))
	s.mux.HandleFunc("GET /api/tracks/{id}", s.auth(s.handleTrackDetail))
	s.mux.HandleFunc("POST /api/tracks/{id}/edit", s.auth(s.handleTrackEdit))
	s.mux.HandleFunc("GET /api/tracks/{id}/cover", s.auth(s.handleCoverGet))
	s.mux.HandleFunc("POST /api/tracks/{id}/cover", s.auth(s.handleCoverPost))
	s.mux.HandleFunc("GET /api/tracks/{id}/lyrics", s.auth(s.handleLyricsGet))
	s.mux.HandleFunc("POST /api/tracks/{id}/lyrics", s.auth(s.handleLyricsPost))
	s.mux.HandleFunc("POST /api/tracks/{id}/candidates", s.auth(s.handleCandidateSearch))
	s.mux.HandleFunc("POST /api/tracks/{id}/decision", s.auth(s.handleDecision))
	s.mux.HandleFunc("POST /api/tracks/reject", s.auth(s.handleTracksReject))
	s.mux.HandleFunc("POST /api/tracks/{id}/reject", s.auth(s.handleTrackReject))
	s.mux.HandleFunc("POST /api/tracks/{id}/undo", s.auth(s.handleUndo))

	s.mux.HandleFunc("GET /api/jobs", s.auth(s.handleJobsList))
	s.mux.HandleFunc("POST /api/jobs", s.auth(s.handleJobsCreate))
	s.mux.HandleFunc("GET /api/jobs/{id}", s.auth(s.handleJobGet))

	s.mux.HandleFunc("GET /api/runs", s.auth(s.handleRuns))
	s.mux.HandleFunc("GET /api/runs/{id}", s.auth(s.handleRunGet))

	s.mux.HandleFunc("GET /api/sources", s.auth(s.handleSources))
	s.mux.HandleFunc("POST /api/sources/{id}/test", s.auth(s.handleSourceTest))
	s.mux.HandleFunc("GET /api/source-priority", s.auth(s.handleSourcePriorityGet))
	s.mux.HandleFunc("PUT /api/source-priority", s.auth(s.handleSourcePriorityPut))

	// M4 profiles are presentation preferences only; every route is behind the
	// normal session (and CSRF for mutations).
	s.mux.HandleFunc("GET /api/profiles", s.auth(s.handleProfilesList))
	s.mux.HandleFunc("POST /api/profiles", s.auth(s.handleProfileCreate))
	s.mux.HandleFunc("GET /api/profiles/current", s.auth(s.handleProfileCurrent))
	s.mux.HandleFunc("GET /api/profiles/registry", s.auth(s.handleProfileRegistry))
	s.mux.HandleFunc("GET /api/home/registry", s.auth(s.handleProfileRegistry))
	s.mux.HandleFunc("GET /api/profiles/{id}", s.auth(s.handleProfileGet))
	s.mux.HandleFunc("PUT /api/profiles/{id}", s.auth(s.handleProfileUpdate))
	s.mux.HandleFunc("DELETE /api/profiles/{id}", s.auth(s.handleProfileDelete))
	s.mux.HandleFunc("POST /api/profiles/{id}/activate", s.auth(s.handleProfileActivate))
	s.mux.HandleFunc("POST /api/profiles/{id}/reset", s.auth(s.handleProfileReset))
	s.mux.HandleFunc("POST /api/profiles/{id}/clone", s.auth(s.handleProfileClone))
	s.mux.HandleFunc("GET /api/profiles/{id}/export", s.auth(s.handleProfileExport))
	s.mux.HandleFunc("POST /api/profiles/import", s.auth(s.handleProfileImport))
	s.mux.HandleFunc("POST /api/profiles/{id}/background", s.auth(s.handleProfileBackground))
	s.mux.HandleFunc("POST /api/profiles/{id}/avatar", s.auth(s.handleProfileAvatar))
	s.mux.HandleFunc("GET /api/profiles/{id}/background", s.auth(s.handleProfileAssetGet))
	s.mux.HandleFunc("GET /api/profiles/{id}/avatar", s.auth(s.handleProfileAssetGet))
	// Unknown API routes are JSON 404s, never the SPA fallback.
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "not_found", "unknown API endpoint")
	})
}

// --- JSON / auth helpers --------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": code, "message": message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, max int64) error {
	if r.Body == nil {
		return errors.New("empty body")
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Reject a second JSON value.
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("body must contain one JSON object")
	}
	return nil
}

func (s *Server) auth(next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(s.sessions.name)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		sess, ok := s.sessions.get(c.Value)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "unauthorized", "session expired or invalid")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !constantTimeEqual(r.Header.Get("X-CSRF-Token"), sess.CSRF) {
				writeErr(w, http.StatusForbidden, "csrf_invalid", "missing or invalid X-CSRF-Token")
				return
			}
		}
		if s.sessions.needsRefresh(sess) {
			if value, nextSess, err := s.sessions.refresh(sess); err == nil {
				s.setSessionCookie(w, value, nextSess.Expires)
				sess = nextSess
			}
		}
		next(w, r, sess)
	}
}

func (s *Server) sessionBody(ctx context.Context, authenticated bool, sess session) map[string]any {
	return map[string]any{
		"authenticated": authenticated, "csrf": func() string {
			if authenticated {
				return sess.CSRF
			}
			return ""
		}(),
		"notice_ack": s.noticeAck(ctx), "writable": s.writable(), "version": s.Version,
	}
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.sessions.name); err == nil {
		if sess, ok := s.sessions.get(c.Value); ok {
			if s.sessions.needsRefresh(sess) {
				if value, nextSess, err := s.sessions.refresh(sess); err == nil {
					s.setSessionCookie(w, value, nextSess.Expires)
					sess = nextSess
				}
			}
			writeJSON(w, http.StatusOK, s.sessionBody(r.Context(), true, sess))
			return
		}
	}
	writeJSON(w, http.StatusOK, s.sessionBody(r.Context(), false, session{}))
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := remoteIP(r)
	if d := s.login.retryAfter(ip); d > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(d.Seconds())+1))
		writeErr(w, http.StatusTooManyRequests, "login_backoff", "too many failed login attempts; try again later")
		return
	}
	// The login POST has no established CSRF token yet. Reject an obvious
	// cross-origin browser request via Origin when present.
	if origin := r.Header.Get("Origin"); origin != "" {
		ou, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(ou.Host, r.Host) {
			writeErr(w, http.StatusForbidden, "origin_invalid", "cross-origin login is not allowed")
			return
		}
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(w, r, &req, 8<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", "body must be {\"token\":\"...\"}")
		return
	}
	tok, ferr := EnsureTokenFile(s.Cfg.Server.TokenFile)
	if ferr != nil {
		writeErr(w, http.StatusInternalServerError, "token_file_error", "login token is unavailable")
		return
	}
	if req.Token == "" || !constantTimeEqual(req.Token, tok) {
		s.login.fail(ip)
		writeErr(w, http.StatusUnauthorized, "invalid_token", "invalid token")
		return
	}
	id, sess, err := s.sessions.create()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "session_error", "cannot create session")
		return
	}
	s.login.success(ip)
	s.setSessionCookie(w, id, sess.Expires)
	writeJSON(w, http.StatusOK, s.sessionBody(r.Context(), true, sess))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request, _ session) {
	s.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) setSessionCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: s.sessions.name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: s.Cfg.Server.CookieSecure, MaxAge: int(s.sessions.ttl.Seconds()), Expires: expires,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: s.sessions.name, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: s.Cfg.Server.CookieSecure, MaxAge: -1, Expires: time.Unix(1, 0),
	})
}

// --- notice ---------------------------------------------------------------

func (s *Server) noticeBody(ctx context.Context) map[string]any {
	ver, acceptedNS, via, remote, ok, _ := s.Store.NoticeAck(ctx)
	return map[string]any{
		"version": notice.Version, "ack": ok, "accepted_ns": acceptedNS, "accepted_via": via,
		"accepted_remote": remote, "text": notice.Text(s.Cfg, s.writable()), "roots": s.Cfg.Library.Roots,
		"writable": s.writable(), "backup": map[string]any{
			"retain_backups": s.Cfg.Write.RetainBackups, "backup_keep_days": s.Cfg.Write.BackupKeepDays,
			"backup_max_gb": s.Cfg.Write.BackupMaxGB,
		}, "stored_notice_version": ver,
	}
}

func (s *Server) handleNotice(w http.ResponseWriter, r *http.Request, _ session) {
	writeJSON(w, http.StatusOK, s.noticeBody(r.Context()))
}

func (s *Server) handleNoticeAccept(w http.ResponseWriter, r *http.Request, _ session) {
	var req struct {
		Accept bool `json:"accept"`
	}
	if r.ContentLength != 0 {
		_ = decodeJSON(w, r, &req, 8<<10)
	}
	if err := s.Store.AcceptNotice(r.Context(), notice.Version, "web", remoteIP(r)); err != nil {
		writeErr(w, http.StatusInternalServerError, "notice_write_failed", "could not record notice acknowledgement")
		return
	}
	writeJSON(w, http.StatusOK, s.noticeBody(r.Context()))
}

// --- stats ----------------------------------------------------------------

type statsResponse struct {
	Version string `json:"version"`
	*catalog.Stats
	TrendSVG string `json:"trend_svg"`
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request, _ session) {
	opt, err := parseStatsQuery(r)
	if err != nil {
		var uq *statsQueryError
		if errors.As(err, &uq) {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "invalid_components", "message": err.Error(),
				"details": map[string]any{"unknown": []string{uq.ID}},
			})
			return
		}
		writeErr(w, http.StatusBadRequest, "invalid_stats_query", err.Error())
		return
	}
	if len(opt.IDs) > 0 {
		s.handleStatsComponents(w, r, opt)
		return
	}
	st, err := s.Store.Stats(r.Context(), catalog.StatsOptions{WorkerAvailable: s.workerAvail})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "stats_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, statsResponse{Version: s.Version, Stats: &st, TrendSVG: renderTrendSVG(st.StatsDaily)})
}

// --- source health --------------------------------------------------------

func (s *Server) handleSources(w http.ResponseWriter, r *http.Request, _ session) {
	items, err := s.Store.ListProviderHealth(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "sources_failed", err.Error())
		return
	}
	if items == nil {
		items = []catalog.ProviderHealth{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleSourceTest(w http.ResponseWriter, r *http.Request, _ session) {
	id := r.PathValue("id")
	if !validSourceID(id) {
		writeErr(w, http.StatusBadRequest, "invalid_source", "invalid source id")
		return
	}
	items, err := s.Store.ListProviderHealth(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "sources_failed", err.Error())
		return
	}
	found := false
	for _, h := range items {
		if h.Provider == id {
			found = true
			break
		}
	}
	if !found {
		writeErr(w, http.StatusNotFound, "source_not_found", "source has not been loaded by a worker yet")
		return
	}
	var req struct {
		Mode    string `json:"mode"`
		Fixture string `json:"fixture"`
		Section string `json:"section"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(w, r, &req, 8<<10); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
			return
		}
	}
	if req.Mode == "" {
		req.Mode = "fixture"
	}
	if req.Mode != "fixture" && req.Mode != "live" {
		writeErr(w, http.StatusBadRequest, "invalid_mode", "mode must be fixture or live")
		return
	}
	if req.Fixture != "" && (filepath.IsAbs(req.Fixture) || strings.Contains(req.Fixture, "..")) {
		writeErr(w, http.StatusBadRequest, "invalid_fixture", "fixture must be relative to the source directory")
		return
	}
	payload, _ := json.Marshal(map[string]any{"provider": id, "mode": req.Mode, "fixture": req.Fixture, "section": req.Section})
	job, started, err := s.enqueue(r.Context(), "provider_test", string(payload), 0, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job_id": job.ID, "state": job.State, "worker_started": started})
}

func validSourceID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

// --- jobs / runs ----------------------------------------------------------

type apiJob struct {
	ID           int64  `json:"id"`
	Kind         string `json:"kind"`
	State        string `json:"state"`
	Priority     int64  `json:"priority"`
	RequestedBy  string `json:"requested_by"`
	Attempts     int64  `json:"attempts"`
	NextRunNS    int64  `json:"next_run_ns"`
	LeaseUntilNS int64  `json:"lease_until_ns"`
	LastError    string `json:"last_error"`
	CreatedNS    int64  `json:"created_ns"`
	Payload      any    `json:"payload"`
	Result       any    `json:"result"`
	PayloadJSON  string `json:"payload_json"`
	ResultJSON   string `json:"result_json"`
}

func toAPIJob(j catalog.Job) apiJob {
	out := apiJob{ID: j.ID, Kind: j.Kind, State: j.State, Priority: j.Priority, RequestedBy: j.RequestedBy,
		Attempts: j.Attempts, NextRunNS: j.NextRunNS, LeaseUntilNS: j.LeaseUntilNS, LastError: j.LastError,
		CreatedNS: j.CreatedNS, Payload: map[string]any{}, Result: map[string]any{},
		PayloadJSON: j.PayloadJSON, ResultJSON: j.ResultJSON}
	var tmp any
	if json.Unmarshal([]byte(j.PayloadJSON), &tmp) == nil {
		out.Payload = tmp
	}
	if json.Unmarshal([]byte(j.ResultJSON), &tmp) == nil {
		out.Result = tmp
	}
	return out
}

func (s *Server) handleJobsList(w http.ResponseWriter, r *http.Request, _ session) {
	state := r.URL.Query().Get("state")
	kind := r.URL.Query().Get("kind")
	switch state {
	case "", "queued", "running", "verifying", "done", "failed", "canceled":
	default:
		writeErr(w, http.StatusBadRequest, "invalid_state", "unknown job state")
		return
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	jobs, err := s.Store.ListJobs(r.Context(), state, kind, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "jobs_failed", err.Error())
		return
	}
	out := make([]apiJob, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, toAPIJob(j))
	}
	total, _ := s.Store.CountJobs(r.Context(), state, kind)
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": total})
}

func (s *Server) handleJobGet(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid_id", "job id must be an integer")
		return
	}
	j, err := s.Store.GetJob(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "job_not_found", "job not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "job_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toAPIJob(j))
}

func (s *Server) handleJobsCreate(w http.ResponseWriter, r *http.Request, _ session) {
	var req struct {
		Kind     string `json:"kind"`
		DryRun   bool   `json:"dry_run"`
		Provider string `json:"provider"`
		TrackID  int64  `json:"track_id"`
		Budget   int    `json:"budget"`
	}
	if err := decodeJSON(w, r, &req, 16<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.DryRun {
		writeErr(w, http.StatusBadRequest, "dry_run_unsupported", "there is no dry-run mode")
		return
	}
	var payload map[string]any
	switch req.Kind {
	case "scan":
		payload = map[string]any{}
	case "scrape":
		budget := req.Budget
		if budget <= 0 {
			budget = s.Cfg.Limits.RequestsPerRun
		}
		if budget > s.Cfg.Limits.RequestsPerRun {
			budget = s.Cfg.Limits.RequestsPerRun
		}
		payload = map[string]any{"budget": budget, "provider": req.Provider, "track_id": req.TrackID}
	case "provider_test":
		if req.Provider == "" {
			writeErr(w, http.StatusBadRequest, "provider_required", "provider is required")
			return
		}
		payload = map[string]any{"provider": req.Provider, "mode": "fixture"}
	default:
		writeErr(w, http.StatusBadRequest, "invalid_kind", "kind must be scan, scrape, or provider_test")
		return
	}
	if req.Kind == "scrape" {
		if ok, err := s.noticeAckOrErr(w, r); err != nil || !ok {
			_ = err
			return
		}
	}
	b, _ := json.Marshal(payload)
	job, started, err := s.enqueue(r.Context(), req.Kind, string(b), 0, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job_id": job.ID, "state": job.State, "worker_started": started, "id": job.ID})
}

func (s *Server) handleRuns(w http.ResponseWriter, r *http.Request, _ session) {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	runs, err := s.Store.ListRuns(r.Context(), limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "runs_failed", err.Error())
		return
	}
	if runs == nil {
		runs = []catalog.Run{}
	}
	total, _ := s.Store.CountRuns(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"items": runs, "total": total})
}

func (s *Server) handleRunGet(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid_id", "run id must be an integer")
		return
	}
	run, err := s.Store.GetRun(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "run_not_found", "run not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "run_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, run)
}

// --- enqueue / worker launch ---------------------------------------------

func (s *Server) enqueue(ctx context.Context, kind, payload string, priority int64, requestedBy string) (catalog.Job, bool, error) {
	j, err := s.Store.EnqueueJob(ctx, kind, payload, priority, requestedBy)
	if err != nil {
		return j, false, err
	}
	started := s.startWorker()
	return j, started, nil
}

func (s *Server) startWorker() bool {
	if s.LaunchWorker != nil {
		return s.LaunchWorker()
	}
	if !s.Cfg.Server.AutoWorker || !s.workerAvail || s.workerExe == "" {
		return false
	}
	args := []string{"work"}
	if s.ConfigPath != "" {
		args = append(args, "--config", s.ConfigPath)
	}
	cmd := exec.Command(s.workerExe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return false
	}
	go func() { _ = cmd.Wait() }()
	return true
}

// noticeAckOrErr writes the 409 and returns false when no acknowledgement
// exists. It is the same one-time global check the worker repeats.
func (s *Server) noticeAckOrErr(w http.ResponseWriter, r *http.Request) (bool, error) {
	ok := s.noticeAck(r.Context())
	if !ok {
		writeErr(w, http.StatusConflict, "notice_required", "使用须知尚未确认；请先在网页确认或运行 nomess notice accept --yes")
		return false, errors.New("notice_required")
	}
	return true, nil
}

// --- small shared helpers -------------------------------------------------

func parseTrackID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid track id")
	}
	return id, nil
}

func validDirParam(d string) error {
	if d == "" {
		return nil
	}
	if strings.HasPrefix(d, "/") || strings.HasPrefix(d, "\\") {
		return errors.New("dir must be relative to a configured root")
	}
	clean := filepath.ToSlash(filepath.Clean(d))
	if clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return errors.New("dir escapes the configured root")
	}
	return nil
}

func fileSigOfTrack(t catalog.Track) string { return t.FileSig }

var _ = scanner.FileSig
var _ = writer.SecureTrackPath
