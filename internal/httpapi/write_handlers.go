package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"lyra/internal/catalog"
	"lyra/internal/scanner"
	"lyra/internal/writer"
)

func writeAccepted(w http.ResponseWriter, jobID int64, state string, started bool) {
	writeJSON(w, http.StatusAccepted, map[string]any{"job_id": jobID, "state": state, "worker_started": started})
}

func (s *Server) currentTrack(w http.ResponseWriter, r *http.Request) (catalog.Track, int64, bool) {
	id, err := parseTrackID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_track", "track id must be a positive integer")
		return catalog.Track{}, 0, false
	}
	t, err := s.Store.GetTrack(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "track_not_found", "track not found")
		return t, 0, false
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "track_failed", err.Error())
		return t, 0, false
	}
	return t, id, true
}

// handleCandidateSearch enqueues a candidate-only chain search for one field.
// It does not write the library and therefore does not require the first-use
// notice acknowledgement; the worker still enforces that writer path separately.
func (s *Server) handleCandidateSearch(w http.ResponseWriter, r *http.Request, _ session) {
	t, _, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	var req struct {
		Field string `json:"field"`
	}
	if err := decodeJSON(w, r, &req, 4<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	field := strings.TrimSpace(req.Field)
	switch field {
	case "tags", "cover", "lyrics", "missing":
	default:
		writeErr(w, http.StatusBadRequest, "invalid_field", "field must be tags, cover, lyrics, or missing")
		return
	}
	payload, _ := json.Marshal(map[string]any{"track_id": t.ID, "field": field})
	job, started, err := s.enqueue(r.Context(), "candidates", string(payload), 0, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

func (s *Server) handleTrackEdit(w http.ResponseWriter, r *http.Request, _ session) {
	t, id, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	var req struct {
		FileSig             string          `json:"file_sig"`
		Fields              json.RawMessage `json:"fields"`
		AllowExternalChange bool            `json:"allow_external_change"`
	}
	if err := decodeJSON(w, r, &req, 2<<20); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.FileSig == "" {
		writeErr(w, http.StatusBadRequest, "file_sig_required", "file_sig is required")
		return
	}
	if !req.AllowExternalChange {
		if req.FileSig != t.FileSig {
			writeErr(w, http.StatusConflict, "file_changed", "文件已变化，请刷新")
			return
		}
		if changed, err := writer.TrackFileChanged(t); err != nil || changed {
			writeErr(w, http.StatusConflict, "file_changed", "文件已被外部修改，请确认后继续")
			return
		}
	}
	fields, err := validateEditFields(req.Fields)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_fields", err.Error())
		return
	}
	payload, _ := json.Marshal(map[string]any{"track_id": id, "file_sig": req.FileSig, "fields": fields, "allow_external_change": req.AllowExternalChange})
	job, started, err := s.enqueue(r.Context(), "edit", string(payload), 20, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

func validateEditFields(raw json.RawMessage) (map[string]json.RawMessage, error) {
	if len(raw) == 0 {
		return nil, errors.New("fields is required")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, errors.New("fields must be an object")
	}
	if len(fields) == 0 {
		return nil, errors.New("fields is empty")
	}
	if len(fields) > 8 {
		return nil, errors.New("too many fields")
	}
	allowed := map[string]bool{"title": true, "artists": true, "album": true, "album_artist": true, "year": true, "genre": true, "track_number": true, "disc_number": true}
	for k, v := range fields {
		if !allowed[k] {
			return nil, fmt.Errorf("unknown field %q", k)
		}
		var one string
		if err := json.Unmarshal(v, &one); err == nil {
			if len(one) > 1024 || strings.ContainsAny(one, "\x00\r\n") {
				return nil, fmt.Errorf("field %s is too long or contains a newline", k)
			}
			continue
		}
		var many []string
		if err := json.Unmarshal(v, &many); err == nil {
			if k != "artists" {
				return nil, fmt.Errorf("field %s must be a string", k)
			}
			if len(many) > 32 {
				return nil, errors.New("too many artists")
			}
			for _, x := range many {
				if len(x) > 1024 || strings.ContainsAny(x, "\x00\r\n") {
					return nil, errors.New("artist value is too long or contains a newline")
				}
			}
			continue
		}
		return nil, fmt.Errorf("field %s must be a string or string array", k)
	}
	return fields, nil
}

func (s *Server) handleLyricsPost(w http.ResponseWriter, r *http.Request, _ session) {
	t, id, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	var req struct {
		FileSig             string `json:"file_sig"`
		LRC                 string `json:"lrc"`
		Target              string `json:"target"`
		AllowExternalChange bool   `json:"allow_external_change"`
	}
	if err := decodeJSON(w, r, &req, 2<<20); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.FileSig == "" {
		writeErr(w, http.StatusBadRequest, "file_sig_required", "file_sig is required")
		return
	}
	if !req.AllowExternalChange {
		if req.FileSig != t.FileSig {
			writeErr(w, http.StatusConflict, "file_changed", "文件已变化，请刷新")
			return
		}
		if changed, err := writer.TrackFileChanged(t); err != nil || changed {
			writeErr(w, http.StatusConflict, "file_changed", "文件已被外部修改，请确认后继续")
			return
		}
	}
	if req.LRC == "" {
		writeErr(w, http.StatusBadRequest, "lyrics_empty", "lrc is empty")
		return
	}
	if !utf8.ValidString(req.LRC) {
		writeErr(w, http.StatusBadRequest, "lyrics_not_utf8", "lyrics must be UTF-8")
		return
	}
	if !scanner.HasTimeline(req.LRC) {
		writeErr(w, http.StatusBadRequest, "lyrics_no_timeline", "lyrics must contain at least one [mm:ss] timestamp")
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.Target))
	if target == "" {
		target = "embedded"
	}
	if target != "embedded" && target != "sidecar" {
		writeErr(w, http.StatusBadRequest, "invalid_target", "target must be embedded or sidecar")
		return
	}
	payload, _ := json.Marshal(map[string]any{"track_id": id, "file_sig": req.FileSig, "action": "lyrics", "lrc": req.LRC, "target": target, "allow_external_change": req.AllowExternalChange})
	job, started, err := s.enqueue(r.Context(), "lyrics", string(payload), 20, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

func (s *Server) handleCoverPost(w http.ResponseWriter, r *http.Request, _ session) {
	t, id, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_upload", "multipart upload is required (max 10 MB)")
		return
	}
	file, header, err := r.FormFile("cover")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cover_required", "multipart field 'cover' is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 10<<20+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "upload_failed", err.Error())
		return
	}
	if len(data) > 10<<20 {
		writeErr(w, http.StatusRequestEntityTooLarge, "cover_too_large", "cover must be <= 10 MB")
		return
	}
	if _, err := writer.ValidateCoverData(data); err != nil {
		writeErr(w, http.StatusUnsupportedMediaType, "unsupported_image", "only JPEG/PNG/WebP images are accepted")
		return
	}
	fileSig := r.FormValue("file_sig")
	allowExternal := r.FormValue("allow_external_change") == "true" || r.FormValue("allow_external_change") == "1"
	if !allowExternal {
		if fileSig != "" && fileSig != t.FileSig {
			writeErr(w, http.StatusConflict, "file_changed", "文件已变化，请刷新")
			return
		}
		if changed, err := writer.TrackFileChanged(t); err != nil || changed {
			writeErr(w, http.StatusConflict, "file_changed", "文件已被外部修改，请确认后继续")
			return
		}
	}
	target := strings.ToLower(strings.TrimSpace(r.FormValue("target")))
	if target == "" {
		target = "embedded"
	}
	if target != "embedded" && target != "sidecar" {
		writeErr(w, http.StatusBadRequest, "invalid_target", "target must be embedded or sidecar")
		return
	}
	if err := os.MkdirAll(s.Cfg.UploadDir(), 0o700); err != nil {
		writeErr(w, http.StatusInternalServerError, "upload_dir", "cannot create upload directory")
		return
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		writeErr(w, http.StatusInternalServerError, "upload_id", "cannot allocate upload id")
		return
	}
	uploadID := hex.EncodeToString(raw[:]) + ".bin"
	upath := filepath.Join(s.Cfg.UploadDir(), uploadID)
	if err := os.WriteFile(upath, data, 0o600); err != nil {
		writeErr(w, http.StatusInternalServerError, "upload_write", "cannot store upload")
		return
	}
	name := ""
	if header != nil {
		name = filepath.Base(header.Filename)
	}
	payload, _ := json.Marshal(map[string]any{"track_id": id, "file_sig": fileSig, "action": "cover", "upload_id": uploadID,
		"filename": name, "content_type": header.Header.Get("Content-Type"), "target": target,
		"allow_external_change": allowExternal})
	job, started, err := s.enqueue(r.Context(), "cover", string(payload), 20, "web")
	if err != nil {
		_ = os.Remove(upath)
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

// handleTrackReject handles the explicit red track-level reject control on the
// tag edit form. It does not write audio; it parks the track and suppresses
// later scheduled/global auto-scrape.
// handleTracksReject enqueues the library bulk-reject action. It accepts a
// bounded, de-duplicated list of track ids and performs the same review-only
// transition as the per-track reject control.
func (s *Server) handleTracksReject(w http.ResponseWriter, r *http.Request, _ session) {
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	var req struct {
		TrackIDs []int64 `json:"track_ids"`
		Reason   string  `json:"reason"`
	}
	if err := decodeJSON(w, r, &req, 64<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if len(req.TrackIDs) == 0 {
		writeErr(w, http.StatusBadRequest, "track_ids_required", "track_ids is required")
		return
	}
	if len(req.TrackIDs) > 500 {
		writeErr(w, http.StatusBadRequest, "too_many_tracks", "at most 500 tracks per batch")
		return
	}
	seen := map[int64]bool{}
	ids := make([]int64, 0, len(req.TrackIDs))
	for _, id := range req.TrackIDs {
		if id <= 0 {
			writeErr(w, http.StatusBadRequest, "invalid_track", "track id must be a positive integer")
			return
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(req.Reason) > 2000 {
		writeErr(w, http.StatusBadRequest, "reason_too_long", "reason is too long")
		return
	}
	payload, _ := json.Marshal(map[string]any{"track_ids": ids, "reason": req.Reason})
	job, started, err := s.enqueue(r.Context(), "track_reject_batch", string(payload), 10, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

func (s *Server) handleTrackReject(w http.ResponseWriter, r *http.Request, _ session) {
	t, _, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(w, r, &req, 8<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if len(req.Reason) > 2000 {
		writeErr(w, http.StatusBadRequest, "reason_too_long", "reason is too long")
		return
	}
	payload, _ := json.Marshal(map[string]any{"track_id": t.ID, "reason": req.Reason})
	job, started, err := s.enqueue(r.Context(), "track_reject", string(payload), 10, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

func (s *Server) handleDecision(w http.ResponseWriter, r *http.Request, _ session) {
	t, trackID, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	_ = t
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	var req struct {
		CandidateID int64    `json:"candidate_id"`
		Accept      []string `json:"accept"`
		Reject      bool     `json:"reject"`
		Reason      string   `json:"reason"`
		Target      string   `json:"target"`
	}
	if err := decodeJSON(w, r, &req, 64<<10); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.CandidateID <= 0 {
		writeErr(w, http.StatusBadRequest, "candidate_required", "candidate_id is required")
		return
	}
	if req.Reject && len(req.Accept) > 0 {
		writeErr(w, http.StatusBadRequest, "invalid_decision", "accept and reject are mutually exclusive")
		return
	}
	if !req.Reject && len(req.Accept) == 0 {
		writeErr(w, http.StatusBadRequest, "invalid_decision", "provide accept fields or reject:true")
		return
	}
	c, err := s.Store.GetCandidate(r.Context(), req.CandidateID)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "candidate_not_found", "candidate not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "candidate_failed", err.Error())
		return
	}
	if c.TrackID != trackID {
		writeErr(w, http.StatusNotFound, "candidate_not_found", "candidate does not belong to this track")
		return
	}
	payload := map[string]any{"track_id": trackID, "candidate_id": c.ID}
	if req.Reject {
		payload["decision"] = "reject"
		payload["reason"] = req.Reason
	} else {
		if c.Kind == "cover" || c.Kind == "lyrics" {
			target := strings.ToLower(strings.TrimSpace(req.Target))
			if target == "" {
				target = "embedded"
			}
			if target != "embedded" && target != "sidecar" {
				writeErr(w, http.StatusBadRequest, "invalid_target", "target must be embedded or sidecar")
				return
			}
			payload["target"] = target
		}
		var detail struct {
			Fields map[string]any `json:"fields"`
		}
		if err := json.Unmarshal([]byte(c.DetailJSON), &detail); err != nil || len(detail.Fields) == 0 {
			writeErr(w, http.StatusConflict, "candidate_fields_missing", "candidate has no mapped fields")
			return
		}
		allowed := map[string]bool{}
		switch c.Kind {
		case "cover":
			allowed["cover"] = true
		case "lyrics":
			allowed["lyrics"] = true
		default:
			for _, f := range []string{"title", "artists", "album", "album_artist", "year", "genre", "track_number", "disc_number"} {
				allowed[f] = true
			}
		}
		seen := map[string]bool{}
		for _, f := range req.Accept {
			if !allowed[f] {
				writeErr(w, http.StatusBadRequest, "invalid_fields", "unknown accept field "+f)
				return
			}
			if seen[f] {
				writeErr(w, http.StatusBadRequest, "invalid_fields", "duplicate accept field "+f)
				return
			}
			seen[f] = true
			if c.Kind == "tags" {
				if _, ok := detail.Fields[f]; !ok {
					writeErr(w, http.StatusBadRequest, "invalid_fields", "candidate has no field "+f)
					return
				}
			}
		}
		payload["decision"] = "accept"
		payload["accept"] = req.Accept
	}
	b, _ := json.Marshal(payload)
	job, started, err := s.enqueue(r.Context(), "decision", string(b), 20, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}

func (s *Server) handleUndo(w http.ResponseWriter, r *http.Request, _ session) {
	_, trackID, ok := s.currentTrack(w, r)
	if !ok {
		return
	}
	if ok, _ := s.noticeAckOrErr(w, r); !ok {
		return
	}
	var req struct {
		DecisionID int64 `json:"decision_id"`
	}
	if err := decodeJSON(w, r, &req, 8<<10); err != nil || req.DecisionID <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid_json", "body must be {\"decision_id\":N}")
		return
	}
	d, err := s.Store.GetDecision(r.Context(), req.DecisionID)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "decision_not_found", "decision not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "decision_failed", err.Error())
		return
	}
	if d.TrackID != trackID {
		writeErr(w, http.StatusNotFound, "decision_not_found", "decision does not belong to this track")
		return
	}
	if d.VerifyState != "verified" || d.UndoState != "" {
		writeErr(w, http.StatusConflict, "undo_not_allowed", "only a verified, not-yet-undone decision can be undone")
		return
	}
	payload, _ := json.Marshal(map[string]any{"track_id": trackID, "decision_id": req.DecisionID})
	job, started, err := s.enqueue(r.Context(), "undo", string(payload), 30, "web")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "enqueue_failed", err.Error())
		return
	}
	writeAccepted(w, job.ID, job.State, started)
}
