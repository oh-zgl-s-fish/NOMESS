package httpapi

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"lyra/internal/catalog"
	"lyra/internal/prefs"
)

type statsComponentQuery struct {
	IDs       []string
	RangeDays int
	TopN      int
	Source    string
	ViewID    string
}

var statsViewIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

func parseStatsQuery(r *http.Request) (statsComponentQuery, error) {
	q := r.URL.Query()
	var out statsComponentQuery
	raw, present := q["components"]
	if !present {
		return out, nil
	}
	known := map[string]bool{}
	for _, c := range prefs.RegistryInfo().Components {
		known[c.ID] = true
	}
	seen := map[string]bool{}
	for _, part := range raw {
		for _, id := range strings.Split(part, ",") {
			id = strings.TrimSpace(id)
			if id == "" {
				return out, errors.New("components must not be empty")
			}
			if !known[id] {
				return out, &statsQueryError{ID: id}
			}
			if !seen[id] {
				seen[id] = true
				out.IDs = append(out.IDs, id)
			}
		}
	}
	if len(out.IDs) == 0 {
		return out, errors.New("components must not be empty")
	}
	if len(out.IDs) > len(prefs.RegistryInfo().Components) {
		return out, errors.New("too many components")
	}
	if v := q.Get("range_days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || (n != 7 && n != 30 && n != 90) {
			return out, errors.New("range_days must be 7, 30, or 90")
		}
		out.RangeDays = n
	}
	if v := q.Get("top_n"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 50 {
			return out, errors.New("top_n must be 1..50")
		}
		out.TopN = n
	}
	if v := q.Get("source"); v != "" {
		if !validSourceID(v) {
			return out, errors.New("source must be a valid provider id")
		}
		out.Source = v
	}
	if v := q.Get("view_id"); v != "" {
		if !statsViewIDPattern.MatchString(v) {
			return out, errors.New("view_id has an invalid format")
		}
		out.ViewID = v
	}
	return out, nil
}

type statsQueryError struct{ ID string }

func (e *statsQueryError) Error() string { return "unknown component " + e.ID }

func (s *Server) handleStatsComponents(w http.ResponseWriter, r *http.Request, opt statsComponentQuery) {
	st, err := s.Store.Stats(r.Context(), catalog.StatsOptions{WorkerAvailable: s.workerAvail})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "stats_failed", err.Error())
		return
	}
	components := map[string]any{}
	cookieID := profileCookieID(r)
	for _, id := range opt.IDs {
		payload, err := s.statsComponent(r.Context(), id, st, opt, cookieID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "stats_failed", err.Error())
			return
		}
		components[id] = payload
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": s.Version, "generated_ns": st.GeneratedNS, "scanned": st.Scanned,
		"requested_components": opt.IDs, "components": components,
	})
}

func (s *Server) statsComponent(ctx context.Context, id string, st catalog.Stats, opt statsComponentQuery, cookieID int64) (any, error) {
	switch id {
	case "kpi":
		return map[string]any{"track_count": st.TrackCount, "album_count": st.AlbumCount, "scanned": st.Scanned}, nil
	case "tag_coverage":
		return st.TagCoverage, nil
	case "cover":
		return st.Cover, nil
	case "lyrics":
		return st.Lyrics, nil
	case "verification":
		if opt.RangeDays > 0 {
			since := time.Now().AddDate(0, 0, -opt.RangeDays).UnixNano()
			v, err := s.Store.VerificationSince(ctx, since)
			if err != nil {
				return nil, err
			}
			return map[string]any{"verified": v.Verified, "rolled_back": v.RolledBack, "restore_failed": v.RestoreFailed, "range_days": opt.RangeDays}, nil
		}
		return st.Verification, nil
	case "writes":
		if opt.RangeDays > 0 {
			since := time.Now().AddDate(0, 0, -opt.RangeDays).UnixNano()
			w, err := s.Store.WritesSince(ctx, since)
			if err != nil {
				return nil, err
			}
			return map[string]any{"today": st.Writes.Today, "last_7_days": st.Writes.Last7Days, "range": w, "range_days": opt.RangeDays}, nil
		}
		return st.Writes, nil
	case "sources":
		return filterSources(st.Sources, opt.Source), nil
	case "trend":
		days := opt.RangeDays
		if days == 0 {
			days = 30
		}
		daily := filterStatDays(st.StatsDaily, days)
		return map[string]any{
			"range_days": days, "has_trends": len(daily) > 0,
			"stats_daily": daily, "trend_svg": renderTrendSVG(daily),
		}, nil
	case "recent_runs":
		runs := filterRecentRuns(st.RecentRuns, opt.RangeDays)
		n := opt.TopN
		if n == 0 {
			n = 10
		}
		if len(runs) > n {
			runs = runs[:n]
		}
		if runs == nil {
			runs = []catalog.Run{}
		}
		return runs, nil
	case "review":
		n := opt.TopN
		if n == 0 {
			n = 5
		}
		items, err := s.Store.ReviewTracks(ctx, n)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(items))
		for _, t := range items {
			out = append(out, map[string]any{
				"id": t.ID, "rel_path": t.RelPath, "title": t.Title,
				"artist": firstArtist(t.Artists), "state": t.State,
			})
		}
		return map[string]any{"states": st.States, "items": out}, nil
	case "actions":
		return map[string]any{"items": prefs.RegistryInfo().SystemActions}, nil
	case "missing_cover_dirs":
		n := opt.TopN
		if n == 0 {
			n = 5
		}
		items, err := s.Store.MissingCoverDirs(ctx, n)
		if err != nil {
			return nil, err
		}
		if items == nil {
			items = []catalog.CoverDirCount{}
		}
		return items, nil
	case "disk_cache":
		return s.diskCache(ctx), nil
	case "saved_view_counts":
		return s.savedViewCounts(cookieID, opt.ViewID), nil
	case "quick_actions":
		return s.quickActions(cookieID), nil
	case "system_status":
		var last int64
		for _, run := range st.RecentRuns {
			if run.StartedNS > last {
				last = run.StartedNS
			}
		}
		return map[string]any{
			"version": s.Version, "worker": st.Worker, "scanned": st.Scanned,
			"track_count": st.TrackCount, "album_count": st.AlbumCount,
			"sources_enabled": st.Sources.Enabled, "sources_total": st.Sources.Total,
			"last_run_ns": last,
		}, nil
	default:
		return nil, errors.New("unknown component " + id)
	}
}

func firstArtist(xs []string) string {
	if len(xs) == 0 {
		return ""
	}
	return xs[0]
}

func filterSources(src catalog.SourceSummary, source string) catalog.SourceSummary {
	if source == "" {
		return src
	}
	out := catalog.SourceSummary{Items: []catalog.ProviderHealth{}}
	for _, item := range src.Items {
		if item.Provider != source {
			continue
		}
		out.Items = append(out.Items, item)
		if item.Enabled {
			out.Enabled++
		}
		out.Total++
		if item.Status == "rule_error" {
			out.RuleErrors++
		}
	}
	return out
}

func filterStatDays(xs []catalog.StatDaily, days int) []catalog.StatDaily {
	cutoff := time.Now().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	out := make([]catalog.StatDaily, 0, len(xs))
	for _, x := range xs {
		if x.Day >= cutoff {
			out = append(out, x)
		}
	}
	return out
}

func filterRecentRuns(xs []catalog.Run, days int) []catalog.Run {
	if days <= 0 {
		return append([]catalog.Run{}, xs...)
	}
	cutoff := time.Now().AddDate(0, 0, -days).UnixNano()
	out := make([]catalog.Run, 0, len(xs))
	for _, x := range xs {
		if x.StartedNS >= cutoff {
			out = append(out, x)
		}
	}
	return out
}

func (s *Server) savedViewCounts(cookieID int64, viewID string) map[string]any {
	out := map[string]any{"total": 0, "pinned": 0, "items": []map[string]any{}, "view_id": ""}
	_, d, err := s.prefs.Active(context.Background(), cookieID)
	if err != nil {
		return out
	}
	total := len(d.Views)
	pinned := 0
	items := make([]map[string]any, 0, total)
	for _, v := range d.Views {
		if v.Pinned {
			pinned++
		}
		if viewID != "" && v.ID != viewID {
			continue
		}
		items = append(items, map[string]any{"id": v.ID, "name": v.Name, "pinned": v.Pinned})
	}
	out["total"] = total
	out["pinned"] = pinned
	out["items"] = items
	out["view_id"] = viewID
	return out
}

func (s *Server) quickActions(cookieID int64) map[string]any {
	items := []map[string]any{}
	_, d, err := s.prefs.Active(context.Background(), cookieID)
	if err != nil {
		return map[string]any{"items": items}
	}
	for _, v := range d.Views {
		if !v.Pinned {
			continue
		}
		items = append(items, map[string]any{
			"id": v.ID, "name": v.Name,
			"url": "/library?view=" + url.QueryEscape(v.ID),
		})
	}
	return map[string]any{"items": items}
}

func (s *Server) diskCache(ctx context.Context) map[string]any {
	out := map[string]any{"cache_bytes": int64(0), "database_bytes": int64(0), "disk_free_bytes": int64(0), "disk_total_bytes": int64(0)}
	if cache, err := filepath.Abs(s.Cfg.CacheDir()); err == nil {
		var n int64
		_ = filepath.WalkDir(cache, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			if info, e := d.Info(); e == nil {
				n += info.Size()
			}
			return nil
		})
		out["cache_bytes"] = n
	}
	db := s.Cfg.DBPath()
	var dbBytes int64
	for _, p := range []string{db, db + "-wal", db + "-shm"} {
		if st, err := os.Stat(p); err == nil {
			dbBytes += st.Size()
		}
	}
	out["database_bytes"] = dbBytes
	var st unix.Statfs_t
	if err := unix.Statfs(s.Cfg.Server.DataDir, &st); err == nil {
		out["disk_free_bytes"] = int64(st.Bavail) * int64(st.Bsize)
		out["disk_total_bytes"] = int64(st.Blocks) * int64(st.Bsize)
	}
	return out
}
