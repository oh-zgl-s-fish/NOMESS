package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dhowden/tag"

	"lyra/internal/audio"
	"lyra/internal/catalog"
	"lyra/internal/scanner"
	"lyra/internal/writer"
)

var allowedFilters = map[string]bool{
	"": true, "all": true, "missing_cover": true, "missing_lyrics": true,
	"missing_title": true, "missing_artist": true, "missing_album": true,
	"missing_year": true, "missing_genre": true, "missing_album_artist": true,
	"missing_track_number": true, "missing_disc_number": true,
	"needs_review": true, "no_match": true, "error": true, "new": true,
	"queued": true, "matched_auto": true, "blacklisted": true,
}

var allowedTrackSorts = map[string]bool{
	"rel_path": true, "title": true, "artist": true, "album": true, "year": true,
	"mtime": true, "size": true, "duration_ms": true, "format": true, "state": true,
}

func (s *Server) handleTracks(w http.ResponseWriter, r *http.Request, _ session) {
	q := r.URL.Query()
	f := catalog.TrackFilter{Filter: q.Get("filter"), Q: strings.TrimSpace(q.Get("q")), Page: 1, PageSize: 100,
		Sort: "rel_path", Order: "asc"}
	if v := q.Get("sort"); v != "" {
		if !allowedTrackSorts[v] {
			writeErr(w, http.StatusBadRequest, "invalid_sort", "unknown sort field")
			return
		}
		f.Sort = v
	}
	if v := q.Get("order"); v != "" {
		if v != "asc" && v != "desc" {
			writeErr(w, http.StatusBadRequest, "invalid_sort", "order must be asc or desc")
			return
		}
		f.Order = v
	}
	if !allowedFilters[f.Filter] {
		writeErr(w, http.StatusBadRequest, "invalid_filter", "unknown filter")
		return
	}
	if v := q.Get("root"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusBadRequest, "invalid_root", "root must be a root id")
			return
		}
		f.RootID = id
	}
	f.Dir = q.Get("dir")
	if err := validDirParam(f.Dir); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_path", err.Error())
		return
	}
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeErr(w, http.StatusBadRequest, "invalid_page", "page must be >= 1")
			return
		}
		f.Page = n
	}
	if v := q.Get("page_size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			writeErr(w, http.StatusBadRequest, "invalid_page_size", "page_size must be between 1 and 200")
			return
		}
		f.PageSize = n
	}
	if len([]rune(f.Q)) > 200 {
		writeErr(w, http.StatusBadRequest, "query_too_long", "q is limited to 200 characters")
		return
	}
	items, total, err := s.Store.ListTracks(r.Context(), f)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "tracks_failed", err.Error())
		return
	}
	if items == nil {
		items = []catalog.TrackItem{}
	}
	roots, _ := s.Store.ListRoots(r.Context())
	if roots == nil {
		roots = []catalog.Root{}
	}
	dirs, _ := s.Store.ListDirsFor(r.Context(), catalog.TrackFilter{RootID: f.RootID, Dir: f.Dir, Filter: f.Filter, Q: f.Q}, 500)
	if dirs == nil {
		dirs = []string{}
	}
	pages := 0
	if total > 0 {
		pages = int(math.Ceil(float64(total) / float64(f.PageSize)))
	}
	globalCount, _ := s.Store.TrackCount(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": f.Page, "page_size": f.PageSize, "total_pages": pages,
		"roots": roots, "dirs": dirs, "filter": f.Filter, "q": f.Q,
		"sort": f.Sort, "order": f.Order, "scanned": globalCount > 0,
	})
}

func (s *Server) loadTrackForPreview(r *http.Request) (catalog.Track, string, error) {
	id, err := parseTrackID(r)
	if err != nil {
		return catalog.Track{}, "", err
	}
	t, err := s.Store.GetTrack(r.Context(), id)
	if err != nil {
		return t, "", err
	}
	audioPath, err := writer.SecureTrackPath(t.Root, t.RelPath)
	if err != nil {
		return t, "", err
	}
	return t, audioPath, nil
}

func (s *Server) coverState(t catalog.Track, audioPath string) (external bool, embedded bool, effective string) {
	dir := filepath.Dir(audioPath)
	if p, _, err := writer.ExternalCover(dir, s.Cfg.Write.CoverName); err == nil && p != "" {
		external = true
	}
	embedded = t.CoverEmbedded
	if embedded {
		// The DB flag is authoritative for embedded art (scanning reads tags);
		// preview will independently decode it when requested.
	}
	switch {
	case external:
		effective = "external"
	case embedded:
		effective = "embedded"
	default:
		effective = "missing"
	}
	return
}

type apiLyricsInfo struct {
	State       string `json:"state"`
	Embedded    bool   `json:"embedded"`
	External    bool   `json:"external"`
	HasTimeline bool   `json:"has_timeline"`
	Effective   string `json:"effective"`
	URL         string `json:"url"`
	Text        string `json:"text"`
	Note        string `json:"note"`
}

func (s *Server) effectiveLyrics(t catalog.Track, audioPath string) apiLyricsInfo {
	out := apiLyricsInfo{State: "missing", Effective: "missing"}
	dir := filepath.Dir(audioPath)
	base := strings.TrimSuffix(filepath.Base(audioPath), filepath.Ext(audioPath))
	// External sidecar wins under the configured Navidrome-style priority.
	if p, err := writer.SidecarLyrics(dir, base); err == nil && p != "" {
		if b, rerr := os.ReadFile(p); rerr == nil {
			out.External = true
			out.State = "external"
			out.Effective = "external"
			out.HasTimeline = scanner.HasTimeline(string(b))
			out.Text = string(b)
			out.Note = "当前配置下外部 .lrc 优先于内嵌歌词"
			if !out.HasTimeline {
				out.Note = "外部歌词没有时间轴（按纯文本生效）"
			}
		}
	}
	if out.External {
		if t.LyricsEmbedded {
			out.Embedded = true
		}
		return out
	}
	if b, err := readEmbeddedLyrics(audioPath); err == nil && strings.TrimSpace(b) != "" {
		out.Embedded = true
		out.Effective = "embedded"
		out.HasTimeline = scanner.HasTimeline(b)
		out.Text = b
		if out.HasTimeline {
			out.State = "embedded"
			out.Note = "当前配置下内嵌歌词生效"
		} else {
			out.State = "plain_only"
			out.Note = "内嵌歌词没有时间轴，按纯文本状态显示，不当作 LRC"
		}
		return out
	}
	return out
}

func readEmbeddedLyrics(audioPath string) (string, error) {
	// FLAC comments have several common lyrics keys (LYRICS, UNSYNCEDLYRICS,
	// SYNCEDLYRICS); read them directly instead of relying on one library key.
	if f, err := os.Open(audioPath); err == nil {
		st, serr := f.Stat()
		if serr == nil {
			if m, perr := audio.ParseFLAC(f, st.Size()); perr == nil {
				for _, b := range m.Blocks {
					if b.Type != audio.FLACVorbisComment {
						continue
					}
					_, comments, cerr := audio.ParseVorbisComment(b.Data)
					if cerr != nil {
						continue
					}
					for _, c := range comments {
						switch strings.ToUpper(c.Key) {
						case "LYRICS", "UNSYNCEDLYRICS", "SYNCEDLYRICS":
							if strings.TrimSpace(c.Value) != "" {
								f.Close()
								return strings.TrimSpace(c.Value), nil
							}
						}
					}
				}
			}
		}
		f.Close()
	}
	f, err := os.Open(audioPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	m, err := tag.ReadFrom(f)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(m.Lyrics()), nil
}

type apiCandidate struct {
	ID           int64          `json:"id"`
	Kind         string         `json:"kind"`
	Provider     string         `json:"provider"`
	ProviderID   string         `json:"provider_id"`
	Score        float64        `json:"score"`
	HardGates    bool           `json:"hard_gates"`
	Reasons      []string       `json:"reasons"`
	Details      map[string]any `json:"details"`
	Fields       map[string]any `json:"fields"`
	ProviderURL  string         `json:"provider_url"`
	RuleSHA      string         `json:"rule_sha"`
	Rejected     bool           `json:"rejected"`
	RejectReason string         `json:"reject_reason"`
	CreatedNS    int64          `json:"created_ns"`
}

func toAPICandidate(c catalog.Candidate) apiCandidate {
	out := apiCandidate{ID: c.ID, Kind: c.Kind, Provider: c.Provider, ProviderID: c.ProviderID, Score: c.Score,
		ProviderURL: c.ProviderURL, RuleSHA: c.RuleSHA, Rejected: c.Rejected, RejectReason: c.RejectReason,
		CreatedNS: c.CreatedNS, Details: map[string]any{}, Fields: map[string]any{}, Reasons: []string{}}
	if c.DetailJSON != "" {
		var raw map[string]any
		if json.Unmarshal([]byte(c.DetailJSON), &raw) == nil {
			out.Details = raw
			if v, ok := raw["hard_gates"].(bool); ok {
				out.HardGates = v
			}
			if v, ok := raw["reasons"].([]any); ok {
				for _, x := range v {
					if s, ok := x.(string); ok {
						out.Reasons = append(out.Reasons, s)
					}
				}
			}
			if v, ok := raw["fields"].(map[string]any); ok {
				out.Fields = v
			}
		}
	}
	return out
}

func (s *Server) handleTrackDetail(w http.ResponseWriter, r *http.Request, _ session) {
	t, audioPath, err := s.loadTrackForPreview(r)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "track_not_found", "track not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_track", err.Error())
		return
	}
	// A file embedded by an external tagger (or otherwise changed outside
	// NOMESS) must not keep showing the old "内嵌：无" database snapshot. Refresh
	// only this track when its on-disk signature differs; a normal reload is
	// then a no-op.
	if changed, changedErr := writer.TrackFileChanged(t); changedErr == nil && changed {
		if refreshErr := scanner.RefreshTrack(r.Context(), s.Store, t); refreshErr == nil {
			if fresh, getErr := s.Store.GetTrack(r.Context(), t.ID); getErr == nil {
				t = fresh
			}
		}
	}
	tags, _ := s.Store.Tags(r.Context(), t.ID)
	if tags == nil {
		tags = []catalog.Tag{}
	}
	cands, _ := s.Store.CandidatesForTrack(r.Context(), t.ID)
	apiCands := make([]apiCandidate, 0, len(cands))
	for _, c := range cands {
		apiCands = append(apiCands, toAPICandidate(c))
	}
	hist, _ := s.Store.DecisionsForTrack(r.Context(), t.ID)
	if hist == nil {
		hist = []catalog.Decision{}
	}
	pids, _ := s.Store.ProviderIDsForTrack(r.Context(), t.ID)
	if pids == nil {
		pids = []catalog.ProviderID{}
	}
	ext, emb, eff := s.coverState(t, audioPath)
	cover := map[string]any{
		"state": eff, "embedded": emb, "external": ext, "effective": eff,
		"url":  "/api/tracks/" + strconv.FormatInt(t.ID, 10) + "/cover",
		"note": "外部 cover.* 优先于内嵌封面",
	}
	if eff == "missing" {
		cover["note"] = "尚无封面"
	}
	lyr := s.effectiveLyrics(t, audioPath)
	lyr.URL = "/api/tracks/" + strconv.FormatInt(t.ID, 10) + "/lyrics"
	writeJSON(w, http.StatusOK, map[string]any{
		"track": t, "tags": tags, "cover": cover, "lyrics": lyr, "candidates": apiCands,
		"history": hist, "provider_ids": pids,
	})
}

func (s *Server) handleCoverGet(w http.ResponseWriter, r *http.Request, _ session) {
	t, audioPath, err := s.loadTrackForPreview(r)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "track_not_found", "track not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_track", err.Error())
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "external" && kind != "embedded" {
		writeErr(w, http.StatusBadRequest, "invalid_kind", "kind must be external or embedded")
		return
	}
	ext, emb, _ := s.coverState(t, audioPath)
	if kind == "" {
		if ext {
			kind = "external"
		} else if emb {
			kind = "embedded"
		}
	}
	var data []byte
	var name string
	if kind == "external" {
		dir := filepath.Dir(audioPath)
		p, _, err := writer.ExternalCover(dir, s.Cfg.Write.CoverName)
		if err == nil && p != "" {
			if st, lerr := os.Lstat(p); lerr == nil && st.Mode()&os.ModeSymlink == 0 {
				data, _ = os.ReadFile(p)
				name = filepath.Base(p)
			}
		}
		if data == nil && r.URL.Query().Get("kind") == "" && emb {
			kind = "embedded"
		}
	}
	if kind == "embedded" && data == nil {
		f, err := os.Open(audioPath)
		if err == nil {
			m, terr := tag.ReadFrom(f)
			if terr == nil && m != nil && m.Picture() != nil {
				data = m.Picture().Data
				name = "cover"
			}
			f.Close()
		}
	}
	if len(data) == 0 {
		writeErr(w, http.StatusNotFound, "cover_not_found", "no cover is available for this track")
		return
	}
	ct := http.DetectContentType(data)
	if !strings.HasPrefix(ct, "image/") {
		ct = mime.TypeByExtension(filepath.Ext(name))
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func (s *Server) handleLyricsGet(w http.ResponseWriter, r *http.Request, _ session) {
	t, audioPath, err := s.loadTrackForPreview(r)
	if errors.Is(err, catalog.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "track_not_found", "track not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_track", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.effectiveLyrics(t, audioPath))
}

// readDiscard is a helper for multipart bodies in tests; real handlers use
// http.MaxBytesReader around the whole request.
func readDiscard(r io.Reader) { _, _ = io.Copy(io.Discard, r) }

var _ = filepath.Separator
