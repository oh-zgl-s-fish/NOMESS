// Package worker is the single library writer. Only a one-shot worker process
// runs it; serve only enqueues jobs and may spawn this command.
package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/providers"
	"lyra/internal/rules"
	"lyra/internal/scanner"
	"lyra/internal/writer"
)

type Worker struct {
	Cfg    config.Config
	Store  *catalog.Store
	Writer *writer.Writer
	lock   *os.File
}

type Summary struct {
	Jobs           int      `json:"jobs"`
	Succeeded      int      `json:"succeeded"`
	Failed         int      `json:"failed"`
	NoticeRequired int      `json:"notice_required"`
	Recovered      int      `json:"recovered"`
	Warnings       []string `json:"warnings,omitempty"`
	LastError      string   `json:"last_error,omitempty"`
}

func New(cfg config.Config, store *catalog.Store) *Worker {
	return &Worker{Cfg: cfg, Store: store, Writer: &writer.Writer{Store: store, Config: cfg.Write}}
}

// Acquire locks the singleton worker. The flock is held for the process
// lifetime and released by Close.
func (w *Worker) Acquire() error {
	if err := os.MkdirAll(w.Cfg.Server.DataDir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(w.Cfg.WorkLockPath(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return errors.New("another nomess worker is already running")
	}
	w.lock = f
	return nil
}

func (w *Worker) Close() {
	if w.lock != nil {
		_ = syscall.Flock(int(w.lock.Fd()), syscall.LOCK_UN)
		_ = w.lock.Close()
		w.lock = nil
	}
}

// Run processes queued jobs until empty (or one when once is true). It performs
// crash recovery before touching any job.
func (w *Worker) Run(ctx context.Context, once bool) (Summary, error) {
	var sum Summary
	if w.lock == nil {
		if err := w.Acquire(); err != nil {
			return sum, err
		}
		defer w.Close()
	}
	if _, err := w.Store.RecoverInterruptedJobs(ctx); err != nil {
		return sum, err
	}
	rec, err := w.Writer.RecoverIntents(ctx)
	if err != nil {
		return sum, err
	}
	sum.Recovered = len(rec)
	pruned, _ := w.Writer.PruneBackups(ctx)
	for _, p := range pruned {
		sum.Warnings = append(sum.Warnings, "pruned retained backup "+p)
	}
	_, _ = w.Store.PruneProviderCache(ctx, int64(w.Cfg.Limits.CacheMaxMB)<<20)
	for _, r := range rec {
		if r.State != "failed_cleanup" && r.State != "finished" && r.State != "rolled_back" {
			sum.Warnings = append(sum.Warnings, fmt.Sprintf("intent %d %s (%s)", r.IntentID, r.State, r.Detail))
		}
	}
	for {
		if err := ctx.Err(); err != nil {
			return sum, err
		}
		job, err := w.Store.ClaimNextJob(ctx)
		if errors.Is(err, catalog.ErrNotFound) {
			break
		}
		if err != nil {
			return sum, err
		}
		sum.Jobs++
		res, perr := w.processJob(ctx, job)
		resultJSON, _ := json.Marshal(res)
		if perr != nil {
			sum.Failed++
			msg := perr.Error()
			if msg == "notice_required" {
				sum.NoticeRequired++
			}
			sum.LastError = msg
			_ = w.Store.SetJobResult(ctx, job.ID, string(resultJSON))
			_ = w.Store.FinishJob(ctx, job.ID, "failed", msg)
		} else {
			sum.Succeeded++
			_ = w.Store.SetJobResult(ctx, job.ID, string(resultJSON))
			_ = w.Store.FinishJob(ctx, job.ID, "done", "")
		}
		if once {
			break
		}
	}
	return sum, nil
}

type jobResult struct {
	TrackID      int64   `json:"track_id,omitempty"`
	CandidateID  int64   `json:"candidate_id,omitempty"`
	DecisionID   int64   `json:"decision_id,omitempty"`
	DecisionIDs  []int64 `json:"decision_ids,omitempty"`
	VerifyState  string  `json:"verify_state,omitempty"`
	VerifyDetail string  `json:"verify_detail,omitempty"`
	ByteExact    *bool   `json:"byte_exact,omitempty"`
	Decision     string  `json:"decision,omitempty"`
	Result       any     `json:"result,omitempty"`
}

func (w *Worker) processJob(ctx context.Context, j catalog.Job) (jobResult, error) {
	// Serve does not write the library; only worker does. The notice gate is
	// enforced here again because a queued job can outlive a deleted DB/session.
	if needsNotice(j.Kind) {
		_, _, _, _, ok, err := w.Store.NoticeAck(ctx)
		if err != nil {
			return jobResult{}, err
		}
		if !ok {
			return jobResult{}, errors.New("notice_required")
		}
	}
	switch j.Kind {
	case "scan":
		return w.jobScan(ctx, j)
	case "scrape":
		return w.jobScrape(ctx, j)
	case "candidates":
		return w.jobCandidates(ctx, j)
	case "provider_test":
		return w.jobProviderTest(ctx, j)
	case "edit":
		return w.jobEdit(ctx, j)
	case "lyrics":
		return w.jobLyrics(ctx, j)
	case "cover":
		return w.jobCover(ctx, j)
	case "decision":
		return w.jobDecision(ctx, j)
	case "track_reject":
		return w.jobTrackReject(ctx, j)
	case "track_reject_batch":
		return w.jobTrackRejectBatch(ctx, j)
	case "undo":
		return w.jobUndo(ctx, j)
	default:
		return jobResult{}, fmt.Errorf("unknown job kind %q", j.Kind)
	}
}

func needsNotice(kind string) bool {
	switch kind {
	case "scan", "provider_test", "candidates":
		return false
	default:
		return true
	}
}

func (w *Worker) jobScan(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		Incremental bool `json:"incremental"`
	}
	if j.PayloadJSON != "" {
		_ = json.Unmarshal([]byte(j.PayloadJSON), &p)
	}
	runID, err := w.Store.CreateRun(ctx, "scan", 0)
	if err != nil {
		return jobResult{}, err
	}
	r := catalog.Run{ID: runID, Trigger: "scan"}
	sc := &scanner.Scanner{Roots: w.Cfg.Library.Roots, FollowSymlinks: w.Cfg.Library.FollowSymlinks}
	res, scanErr := sc.Scan(ctx, w.Store, p.Incremental)
	r.Detail = fmt.Sprintf("scanned=%d unchanged=%d files=%d errors=%d", res.Scanned, res.Unchanged, res.Files, res.Errors)
	if scanErr != nil {
		r.Errors++
		r.ExitState = "failed"
		_ = w.Store.FinishRun(ctx, r)
		return jobResult{Result: res}, scanErr
	}
	if res.Errors > 0 {
		r.ExitState = "partial"
	} else {
		r.ExitState = "ok"
	}
	r.Requests = 0
	_ = w.Store.FinishRun(ctx, r)
	return jobResult{Result: res}, nil
}

type editPayload struct {
	TrackID             int64                      `json:"track_id"`
	FileSig             string                     `json:"file_sig"`
	Fields              map[string]json.RawMessage `json:"fields"`
	AllowExternalChange bool                       `json:"allow_external_change"`
}

func parseFieldValues(raw map[string]json.RawMessage) (map[string][]string, error) {
	out := map[string][]string{}
	for k, v := range raw {
		var s string
		if err := json.Unmarshal(v, &s); err == nil {
			out[k] = []string{s}
			continue
		}
		var arr []string
		if err := json.Unmarshal(v, &arr); err == nil {
			out[k] = arr
			continue
		}
		return nil, fmt.Errorf("field %s must be a string or string array", k)
	}
	return out, nil
}

func (w *Worker) jobEdit(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p editPayload
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid edit payload: %w", err)
	}
	fields, err := parseFieldValues(p.Fields)
	if err != nil {
		return jobResult{}, err
	}
	_ = w.Store.SetJobState(ctx, j.ID, "verifying", "")
	res, err := w.Writer.Apply(ctx, writer.Request{
		TrackID: p.TrackID, ExpectedFileSig: p.FileSig, Mode: "force", Fields: fields,
		AllowExternalChange: p.AllowExternalChange,
		Provider:            "", JobID: j.ID, RequestedBy: j.RequestedBy,
	})
	if err != nil {
		return writerResult(res), err
	}
	return writerResult(res), nil
}

func (w *Worker) jobLyrics(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		TrackID             int64  `json:"track_id"`
		FileSig             string `json:"file_sig"`
		LRC                 string `json:"lrc"`
		Target              string `json:"target"`
		AllowExternalChange bool   `json:"allow_external_change"`
	}
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid lyrics payload: %w", err)
	}
	if p.Target == "" {
		p.Target = "embedded"
	}
	if strings.ToLower(p.Target) != "embedded" && !w.Cfg.Write.LyricsSidecar {
		return jobResult{}, errors.New("lyrics_sidecar_disabled")
	}
	_ = w.Store.SetJobState(ctx, j.ID, "verifying", "")
	res, err := w.Writer.Apply(ctx, writer.Request{
		TrackID: p.TrackID, ExpectedFileSig: p.FileSig, Mode: "force",
		Lyrics: &writer.LyricsInput{Text: p.LRC}, LyricsTarget: p.Target,
		AllowExternalChange: p.AllowExternalChange,
		Provider:            "", JobID: j.ID, RequestedBy: j.RequestedBy,
	})
	if err != nil {
		return writerResult(res), err
	}
	return writerResult(res), nil
}

func (w *Worker) jobCover(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		TrackID             int64  `json:"track_id"`
		FileSig             string `json:"file_sig"`
		UploadID            string `json:"upload_id"`
		Target              string `json:"target"`
		AllowExternalChange bool   `json:"allow_external_change"`
	}
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid cover payload: %w", err)
	}
	if p.UploadID == "" || strings.ContainsAny(p.UploadID, `/\`) || strings.Contains(p.UploadID, "..") {
		return jobResult{}, errors.New("invalid_upload_id")
	}
	data, err := os.ReadFile(filepath.Join(w.Cfg.UploadDir(), p.UploadID))
	if err != nil {
		return jobResult{}, errors.New("upload_not_found")
	}
	defer os.Remove(filepath.Join(w.Cfg.UploadDir(), p.UploadID))
	if p.Target == "" {
		p.Target = "embedded"
	}
	_ = w.Store.SetJobState(ctx, j.ID, "verifying", "")
	res, err := w.Writer.Apply(ctx, writer.Request{
		TrackID: p.TrackID, ExpectedFileSig: p.FileSig, Mode: "force",
		Cover: &writer.CoverInput{Data: data}, CoverTarget: p.Target,
		AllowExternalChange: p.AllowExternalChange,
		Provider:            "", JobID: j.ID, RequestedBy: j.RequestedBy,
	})
	if err != nil {
		return writerResult(res), err
	}
	return writerResult(res), nil
}

func writerResult(res writer.Result) jobResult {
	out := jobResult{TrackID: res.TrackID, VerifyState: res.VerifyState, VerifyDetail: res.VerifyDetail, DecisionIDs: res.DecisionIDs}
	if len(res.Changed) == 1 {
		out.Decision = res.Changed[0]
	}
	return out
}

// jobTrackReject handles the red "驳回" button beside the tag save action.
// It is a review-only operation: no file write, but it parks the track and
// persists auto-scrape suppression until the library file itself is re-reviewed
// through manual candidate actions.
func (w *Worker) jobTrackReject(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		TrackID int64  `json:"track_id"`
		Reason  string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid track_reject payload: %w", err)
	}
	if p.TrackID <= 0 {
		return jobResult{}, errors.New("track_required")
	}
	if err := w.Store.RejectTrack(ctx, p.TrackID, p.Reason); err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			return jobResult{}, errors.New("track_not_found")
		}
		return jobResult{}, err
	}
	return jobResult{TrackID: p.TrackID, Decision: "rejected", Result: map[string]any{"scope": "track", "auto_suppressed": true}}, nil
}

// jobTrackRejectBatch applies the same review-only rejection to a selected set
// of tracks. Partial success is reported honestly; no audio is touched.
func (w *Worker) jobTrackRejectBatch(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		TrackIDs []int64 `json:"track_ids"`
		Reason   string  `json:"reason"`
	}
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid track_reject_batch payload: %w", err)
	}
	if len(p.TrackIDs) == 0 {
		return jobResult{}, errors.New("track_ids_required")
	}
	rejected := 0
	missing := []int64{}
	for _, id := range p.TrackIDs {
		if err := w.Store.RejectTrack(ctx, id, p.Reason); err != nil {
			if errors.Is(err, catalog.ErrNotFound) {
				missing = append(missing, id)
				continue
			}
			return jobResult{}, err
		}
		rejected++
	}
	return jobResult{Decision: "rejected", Result: map[string]any{
		"scope": "track_batch", "requested": len(p.TrackIDs), "rejected": rejected, "missing": missing,
	}}, nil
}

func (w *Worker) jobUndo(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		TrackID    int64 `json:"track_id"`
		DecisionID int64 `json:"decision_id"`
	}
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid undo payload: %w", err)
	}
	_ = w.Store.SetJobState(ctx, j.ID, "verifying", "")
	res, err := w.Writer.Undo(ctx, writer.UndoRequest{TrackID: p.TrackID, DecisionID: p.DecisionID, JobID: j.ID})
	if err != nil {
		return jobResult{TrackID: p.TrackID, DecisionID: p.DecisionID, DecisionIDs: res.DecisionIDs, VerifyState: res.VerifyState}, err
	}
	_ = w.Store.UpdateTrackState(ctx, p.TrackID, "needs_review", "undo")
	be := res.ByteExact
	return jobResult{TrackID: p.TrackID, DecisionID: p.DecisionID, DecisionIDs: res.DecisionIDs, VerifyState: res.VerifyState, ByteExact: &be, VerifyDetail: res.VerifyDetail}, nil
}

func (w *Worker) jobDecision(ctx context.Context, j catalog.Job) (jobResult, error) {
	var p struct {
		TrackID     int64    `json:"track_id"`
		CandidateID int64    `json:"candidate_id"`
		Decision    string   `json:"decision"`
		Accept      []string `json:"accept"`
		Reason      string   `json:"reason"`
		Target      string   `json:"target"`
	}
	if err := json.Unmarshal([]byte(j.PayloadJSON), &p); err != nil {
		return jobResult{}, fmt.Errorf("invalid decision payload: %w", err)
	}
	c, err := w.Store.GetCandidate(ctx, p.CandidateID)
	if err != nil {
		return jobResult{}, errors.New("candidate_not_found")
	}
	if c.TrackID != p.TrackID {
		return jobResult{}, errors.New("candidate_track_mismatch")
	}
	if (c.Kind == "cover" || c.Kind == "lyrics") && p.Target == "" {
		p.Target = "embedded"
	}
	if p.Decision == "reject" {
		if err := w.Store.RejectCandidate(ctx, c.ID, p.Reason); err != nil {
			return jobResult{}, err
		}
		// A rejection is a review decision, not just a hidden row. Park the
		// track so the scheduled auto-scrape will not keep searching/writing
		// it; manual per-field candidate search and acceptance remain available.
		if err := w.Store.UpdateTrackState(ctx, p.TrackID, "blacklisted", "candidate_rejected"); err != nil {
			return jobResult{}, err
		}
		if err := w.Store.SetTrackAutoSuppressed(ctx, p.TrackID); err != nil {
			return jobResult{}, err
		}
		return jobResult{TrackID: p.TrackID, CandidateID: c.ID, Decision: "rejected"}, nil
	}
	if p.Decision != "accept" {
		return jobResult{}, errors.New("invalid_decision")
	}
	if len(p.Accept) == 0 {
		return jobResult{}, errors.New("accept_list_required")
	}
	if c.Kind == "cover" || c.Kind == "lyrics" {
		if len(p.Accept) != 1 || p.Accept[0] != c.Kind {
			return jobResult{}, fmt.Errorf("invalid_fields: expected %s", c.Kind)
		}
		return w.acceptMediaCandidate(ctx, j, c, p.Target)
	}
	// Hard gates guard automatic writes and the browser's "accept all"
	// affordance. Explicit per-field review acceptance is an override; field
	// membership, ownership, file conflict, backup and verify checks remain.
	if _, err := w.Store.GetTrack(ctx, p.TrackID); err != nil {
		return jobResult{}, err
	}
	var detail struct {
		Fields map[string]any `json:"fields"`
	}
	if err := json.Unmarshal([]byte(c.DetailJSON), &detail); err != nil || len(detail.Fields) == 0 {
		return jobResult{}, errors.New("candidate_fields_missing")
	}
	rc, err := rules.CandidateFromMap(&rules.Rule{ID: c.Provider, SHA: c.RuleSHA}, c.ProviderID, detail.Fields)
	if err != nil {
		return jobResult{}, err
	}
	fields := map[string][]string{}
	for _, f := range p.Accept {
		if !writerFieldAllowed(f) {
			return jobResult{}, fmt.Errorf("invalid_fields: %s", f)
		}
		vals := acceptValues(rc, f)
		if vals == nil {
			return jobResult{}, fmt.Errorf("candidate_field_missing: %s", f)
		}
		fields[f] = vals
	}
	_ = w.Store.SetJobState(ctx, j.ID, "verifying", "")
	res, err := w.Writer.Apply(ctx, writer.Request{
		TrackID: p.TrackID, Mode: "force", Fields: fields, Provider: c.Provider,
		CandidateID: c.ID, RuleSHA: c.RuleSHA, JobID: j.ID, RequestedBy: j.RequestedBy,
	})
	if err != nil {
		return writerResult(res), err
	}
	_ = w.Store.UpdateTrackState(ctx, p.TrackID, "matched_auto", "candidate_accepted")
	_ = w.Store.SetProviderID(ctx, p.TrackID, c.Provider, "track", c.ProviderID, c.RuleSHA)
	out := writerResult(res)
	out.CandidateID = c.ID
	out.Decision = "accept"
	return out, nil
}

// acceptMediaCandidate applies a manually chosen cover/lyrics candidate. The
// candidate was produced by a source chain, so the provider rule is loaded
// again and asked for the final asset/lyric text. It still goes through the
// writer's backup/verify/rollback path; no tag fields are accepted here.
func (w *Worker) acceptMediaCandidate(ctx context.Context, j catalog.Job, c catalog.Candidate, target string) (jobResult, error) {
	var detail struct {
		Fields map[string]any `json:"fields"`
	}
	if err := json.Unmarshal([]byte(c.DetailJSON), &detail); err != nil || len(detail.Fields) == 0 {
		return jobResult{}, errors.New("candidate_fields_missing")
	}
	limiter := providers.NewLimiter(w.Cfg.Limits.GlobalRPS)
	budget := providers.NewBudget(w.Cfg.Limits.RequestsPerRun)
	rts, _ := w.loadProviders(ctx, limiter, budget)
	var rt *providerRuntime
	for _, cand := range rts {
		if cand.rule.ID == c.Provider {
			rt = cand
			break
		}
	}
	if rt == nil {
		return jobResult{}, fmt.Errorf("provider_not_enabled: %s", c.Provider)
	}
	rc, err := rules.CandidateFromMap(rt.rule, c.ProviderID, detail.Fields)
	if err != nil {
		return jobResult{}, err
	}
	env := map[string]any{"detail": detail.Fields}
	env["candidate"] = rules.CandidateMap(rc)
	req := writer.Request{
		TrackID: c.TrackID, Mode: "force", Provider: c.Provider,
		CandidateID: c.ID, RuleSHA: c.RuleSHA, JobID: j.ID, RequestedBy: j.RequestedBy,
		CoverTarget: target, LyricsTarget: target,
	}
	switch c.Kind {
	case "cover":
		if len(rt.rule.Cover) > 0 {
			env, err = rt.engine.RunExtra(ctx, "cover", env, rc)
			if err != nil {
				w.persistHealth(ctx, rt)
				return jobResult{}, err
			}
			if m, ok := env["candidate"].(map[string]any); ok {
				if c2, cerr := rules.CandidateFromMap(rt.rule, c.ProviderID, m); cerr == nil {
					rc = c2
				}
			}
		}
		if strings.TrimSpace(rc.CoverURL) == "" {
			w.persistHealth(ctx, rt)
			return jobResult{}, errors.New("cover_url_missing")
		}
		data, derr := w.downloadAsset(ctx, rt, rc.CoverURL)
		w.persistHealth(ctx, rt)
		if derr != nil {
			return jobResult{}, derr
		}
		req.Cover = &writer.CoverInput{Data: data}
		req.CoverProvider, req.CoverCandidateID, req.CoverRuleSHA = rt.rule.ID, c.ID, rt.rule.SHA
	case "lyrics":
		l, _, lerr := rt.engine.Lyrics(ctx, env, rc)
		w.persistHealth(ctx, rt)
		if lerr != nil {
			return jobResult{}, lerr
		}
		if !l.Timeline || strings.TrimSpace(l.LRC) == "" {
			return jobResult{}, errors.New("lyrics_no_timeline")
		}
		req.Lyrics = &writer.LyricsInput{Text: l.LRC}
		req.LyricsProvider, req.LyricsCandidateID, req.LyricsRuleSHA = rt.rule.ID, c.ID, rt.rule.SHA
	default:
		return jobResult{}, fmt.Errorf("unsupported_media_kind: %s", c.Kind)
	}
	_ = w.Store.SetJobState(ctx, j.ID, "verifying", "")
	res, err := w.Writer.Apply(ctx, req)
	if err != nil {
		return writerResult(res), err
	}
	_ = w.Store.SetProviderID(ctx, c.TrackID, c.Provider, c.Kind, c.ProviderID, rt.rule.SHA)
	out := writerResult(res)
	out.CandidateID = c.ID
	out.Decision = "accept"
	return out, nil
}

func writerFieldAllowed(f string) bool {
	switch f {
	case "title", "artists", "album", "album_artist", "year", "genre", "track_number", "disc_number":
		return true
	}
	return false
}

func acceptValues(c providers.Candidate, field string) []string {
	switch field {
	case "title":
		if c.Title == "" {
			return nil
		}
		return []string{c.Title}
	case "artists":
		if len(c.Artists) == 0 {
			return nil
		}
		return append([]string(nil), c.Artists...)
	case "album":
		if c.Album == "" {
			return nil
		}
		return []string{c.Album}
	case "album_artist":
		if c.AlbumArtist == "" {
			return nil
		}
		return []string{c.AlbumArtist}
	case "year":
		if c.Year == "" {
			return nil
		}
		return []string{c.Year}
	case "genre":
		if c.Genre == "" {
			return nil
		}
		return []string{c.Genre}
	case "track_number":
		if c.TrackNumber == 0 {
			return nil
		}
		return []string{fmt.Sprint(c.TrackNumber)}
	case "disc_number":
		if c.DiscNumber == 0 {
			return nil
		}
		return []string{fmt.Sprint(c.DiscNumber)}
	}
	return nil
}

var _ = time.Second
