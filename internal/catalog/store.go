package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("catalog: not found")

type Store struct {
	db   *sql.DB
	path string
	mu   sync.Mutex // serializes schema setup only
}

// Open opens (creating if needed) the catalog, configures WAL and a busy
// timeout, runs quick_check, and applies forward migrations. It deliberately
// does not silently repair a corrupt database.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("catalog: empty db path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	u := url.URL{Scheme: "file", Path: path}
	q := u.Query()
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "synchronous(NORMAL)")
	dsn := u.String() + "?" + q.Encode()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	s := &Store{db: db, path: path}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for _, p := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
	} {
		if _, err := db.ExecContext(ctx, p); err != nil {
			db.Close()
			return nil, fmt.Errorf("sqlite %s: %w", p, err)
		}
	}
	var check string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&check); err != nil {
		db.Close()
		return nil, fmt.Errorf("sqlite quick_check: %w", err)
	}
	if !strings.EqualFold(check, "ok") {
		db.Close()
		return nil, fmt.Errorf("sqlite quick_check failed: %s", check)
	}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) DB() *sql.DB  { return s.db }
func (s *Store) Path() string { return s.path }

func (s *Store) migrate(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > schemaVersion {
		return fmt.Errorf("catalog schema version %d is newer than this binary supports (%d)", v, schemaVersion)
	}
	for i := v; i < len(migrations); i++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version=%d", i+1)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d version: %w", i+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("migration %d commit: %w", i+1, err)
		}
	}
	return nil
}

func nowNS() int64 { return time.Now().UnixNano() }

// --- roots ---------------------------------------------------------------

func (s *Store) SyncRoots(ctx context.Context, paths []string) (map[string]int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Disable roots no longer configured; never delete them (history/ledger).
	if _, err := tx.ExecContext(ctx, "UPDATE roots SET enabled=0"); err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(paths))
	for _, p := range paths {
		if _, err := tx.ExecContext(ctx, "INSERT INTO roots(path,enabled) VALUES(?,1) ON CONFLICT(path) DO UPDATE SET enabled=1", p); err != nil {
			return nil, err
		}
		var id int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM roots WHERE path=?", p).Scan(&id); err != nil {
			return nil, err
		}
		out[p] = id
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) ListRoots(ctx context.Context) ([]Root, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,path,enabled FROM roots ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Root
	for rows.Next() {
		var r Root
		var en int
		if err := rows.Scan(&r.ID, &r.Path, &en); err != nil {
			return nil, err
		}
		r.Enabled = en != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- albums / tracks ------------------------------------------------------

func ensureAlbum(ctx context.Context, tx *sql.Tx, key, album, artist, dir string) (int64, error) {
	if key == "" {
		return 0, errors.New("empty album key")
	}
	ns := nowNS()
	if _, err := tx.ExecContext(ctx, `INSERT INTO albums(album_key,album,album_artist,dir,updated_ns)
		VALUES(?,?,?,?,?)
		ON CONFLICT(album_key) DO UPDATE SET album=excluded.album, album_artist=excluded.album_artist, dir=excluded.dir, updated_ns=excluded.updated_ns`,
		key, album, artist, dir, ns); err != nil {
		return 0, err
	}
	var id int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM albums WHERE album_key=?", key).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// SaveScannedTrack upserts one file observation. When the file signature is
// unchanged, provenance (track_tags.source) and workflow state are preserved;
// when it changed, embedded tag observations replace the old tag rows and the
// track returns to state=new for a fresh scrape.
func (s *Store) SaveScannedTrack(ctx context.Context, t ScannedTrack) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	ns := nowNS()
	albumID, err := ensureAlbum(ctx, tx, t.AlbumKey, t.Album, t.AlbumArtist, t.AlbumDir)
	if err != nil {
		return 0, err
	}
	var id int64
	var tagsCol sql.NullString
	// file_sig is not an int, so scan it separately after finding the row.
	err = tx.QueryRowContext(ctx, `SELECT id,file_sig FROM tracks WHERE root_id=? AND rel_path=?`, t.RootID, t.RelPath).Scan(&id, &tagsCol)
	changed := true
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if err == nil {
		changed = tagsCol.String != t.FileSig
		_, err = tx.ExecContext(ctx, `UPDATE tracks SET inode=?,size=?,mtime_ns=?,format=?,duration_ms=?,file_sig=?,album_id=?,
			cover_state=?,lyrics_state=?,cover_embedded=?,cover_external=?,lyrics_embedded=?,lyrics_external=?,lyrics_plain=?,last_seen_ns=?
			WHERE id=?`,
			t.Inode, t.Size, t.MtimeNS, t.Format, t.DurationMS, t.FileSig, albumID,
			t.CoverState, t.LyricsState, boolInt(t.CoverEmbedded), boolInt(t.CoverExternal),
			boolInt(t.LyricsEmbedded), boolInt(t.LyricsExternal), boolInt(t.LyricsPlain), ns, id)
		if err != nil {
			return 0, err
		}
		if changed {
			if _, err := tx.ExecContext(ctx, `UPDATE tracks SET state='new',state_reason='' WHERE id=?`, id); err != nil {
				return 0, err
			}
		}
	} else {
		res, err := tx.ExecContext(ctx, `INSERT INTO tracks(root_id,rel_path,inode,size,mtime_ns,format,duration_ms,file_sig,album_id,
			cover_state,lyrics_state,cover_embedded,cover_external,lyrics_embedded,lyrics_external,lyrics_plain,
			state,state_reason,first_seen_ns,last_seen_ns)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'new','',?,?)`,
			t.RootID, t.RelPath, t.Inode, t.Size, t.MtimeNS, t.Format, t.DurationMS, t.FileSig, albumID,
			t.CoverState, t.LyricsState, boolInt(t.CoverEmbedded), boolInt(t.CoverExternal),
			boolInt(t.LyricsEmbedded), boolInt(t.LyricsExternal), boolInt(t.LyricsPlain), ns, ns)
		if err != nil {
			return 0, err
		}
		id, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	}
	if changed {
		if _, err := tx.ExecContext(ctx, "DELETE FROM track_tags WHERE track_id=?", id); err != nil {
			return 0, err
		}
		for _, tag := range t.Tags {
			if strings.TrimSpace(tag.Value) == "" {
				continue
			}
			src := tag.Source
			if src == "" {
				src = "embedded"
			}
			un := tag.UpdatedNS
			if un == 0 {
				un = ns
			}
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO track_tags(track_id,field,value,source,updated_ns) VALUES(?,?,?,?,?)`,
				id, tag.Field, tag.Value, src, un); err != nil {
				return 0, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *Store) RecalcAlbums(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ns := nowNS()
	if _, err := tx.ExecContext(ctx, `UPDATE albums SET updated_ns=?`, ns); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE albums SET
		track_count=(SELECT COUNT(*) FROM tracks WHERE tracks.album_id=albums.id),
		cover_state=CASE
			WHEN EXISTS(SELECT 1 FROM tracks WHERE tracks.album_id=albums.id AND tracks.cover_external=1) THEN 'external'
			WHEN EXISTS(SELECT 1 FROM tracks WHERE tracks.album_id=albums.id AND tracks.cover_embedded=1) THEN 'embedded'
			ELSE 'missing' END`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM albums WHERE track_count=0"); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdateTrackState(ctx context.Context, trackID int64, state, reason string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE tracks SET state=?,state_reason=? WHERE id=?", state, reason, trackID)
	return err
}

func (s *Store) UpdateTrackAfterWrite(ctx context.Context, trackID int64, fileSig string, mtimeNS, size int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tracks SET file_sig=?,mtime_ns=?,size=?,state='matched_auto',state_reason='' WHERE id=?`,
		fileSig, mtimeNS, size, trackID)
	return err
}

const trackSelect = `SELECT t.id,t.root_id,r.path,t.rel_path,t.inode,t.size,t.mtime_ns,t.format,t.duration_ms,t.file_sig,
 COALESCE(t.album_id,0),t.cover_state,t.lyrics_state,t.cover_embedded,t.cover_external,t.lyrics_embedded,t.lyrics_external,t.lyrics_plain,
 t.state,t.state_reason,t.auto_suppressed,t.first_seen_ns,t.last_seen_ns
 FROM tracks t JOIN roots r ON r.id=t.root_id`

func scanTrack(sc interface{ Scan(...any) error }) (Track, error) {
	var t Track
	var ce, cx, le, lx, lp, as int
	err := sc.Scan(&t.ID, &t.RootID, &t.Root, &t.RelPath, &t.Inode, &t.Size, &t.MtimeNS, &t.Format, &t.DurationMS, &t.FileSig,
		&t.AlbumID, &t.CoverState, &t.LyricsState, &ce, &cx, &le, &lx, &lp, &t.State, &t.StateReason, &as,
		&t.FirstSeenNS, &t.LastSeenNS)
	t.CoverEmbedded, t.CoverExternal, t.LyricsEmbedded, t.LyricsExternal, t.LyricsPlain, t.AutoSuppressed = ce != 0, cx != 0, le != 0, lx != 0, lp != 0, as != 0
	return t, err
}

func (s *Store) GetTrack(ctx context.Context, id int64) (Track, error) {
	t, err := scanTrack(s.db.QueryRowContext(ctx, trackSelect+" WHERE t.id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Track{}, ErrNotFound
	}
	return t, err
}

func (s *Store) GetTrackByRootRel(ctx context.Context, rootID int64, relPath string) (Track, error) {
	t, err := scanTrack(s.db.QueryRowContext(ctx, trackSelect+" WHERE t.root_id=? AND t.rel_path=?", rootID, relPath))
	if errors.Is(err, sql.ErrNoRows) {
		return Track{}, ErrNotFound
	}
	return t, err
}

func (s *Store) Tags(ctx context.Context, trackID int64) ([]Tag, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT field,value,source,updated_ns FROM track_tags WHERE track_id=? ORDER BY field,value`, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Tag
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.Field, &t.Value, &t.Source, &t.UpdatedNS); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) TagValues(ctx context.Context, trackID int64, field string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT value FROM track_tags WHERE track_id=? AND field=? AND value<>'' ORDER BY id`, trackID, field)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) ReplaceTagsForField(ctx context.Context, trackID int64, field, source string, values []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM track_tags WHERE track_id=? AND field=?", trackID, field); err != nil {
		return err
	}
	now := nowNS()
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO track_tags(track_id,field,value,source,updated_ns) VALUES(?,?,?,?,?)", trackID, field, v, source, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListTracks filters/paginates using only the DB. All user values are bound.
type TrackFilter struct {
	RootID   int64
	Dir      string
	Filter   string
	Q        string
	Sort     string
	Order    string
	Page     int
	PageSize int
}

type TrackItem struct {
	ID          int64    `json:"id"`
	RootID      int64    `json:"root_id"`
	RootPath    string   `json:"-"`
	RelPath     string   `json:"rel_path"`
	Format      string   `json:"format"`
	DurationMS  int64    `json:"duration_ms"`
	Size        int64    `json:"size"`
	MtimeNS     int64    `json:"mtime_ns"`
	FileSig     string   `json:"file_sig"`
	State       string   `json:"state"`
	StateReason string   `json:"state_reason"`
	CoverState  string   `json:"cover_state"`
	LyricsState string   `json:"lyrics_state"`
	AlbumID     int64    `json:"album_id"`
	Title       string   `json:"title"`
	Artists     []string `json:"artists"`
	Album       string   `json:"album"`
	Year        string   `json:"year"`
	Genre       string   `json:"genre"`
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func trackWhere(f TrackFilter) (string, []any) {
	var where []string
	var args []any
	if f.RootID > 0 {
		where = append(where, "t.root_id=?")
		args = append(args, f.RootID)
	}
	if d := strings.Trim(f.Dir, "/"); d != "" {
		where = append(where, `t.rel_path LIKE ? ESCAPE '\'`)
		args = append(args, escapeLike(d)+"/%")
	}
	switch f.Filter {
	case "", "all":
	case "needs_review", "no_match", "error", "new", "queued", "matched_auto", "blacklisted":
		where = append(where, "t.state=?")
		args = append(args, f.Filter)
	case "missing_cover":
		where = append(where, "t.cover_state='missing'")
	case "missing_lyrics":
		where = append(where, "t.lyrics_state='missing'")
	case "missing_title", "missing_artist", "missing_album", "missing_year", "missing_genre", "missing_album_artist", "missing_track_number", "missing_disc_number":
		field := strings.TrimPrefix(f.Filter, "missing_")
		if field == "artist" {
			field = "artist"
		}
		where = append(where, `NOT EXISTS(SELECT 1 FROM track_tags tt WHERE tt.track_id=t.id AND tt.field=? AND tt.value<>'')`)
		args = append(args, field)
	default:
		where = append(where, "0=1")
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		pat := "%" + escapeLike(q) + "%"
		where = append(where, `(t.rel_path LIKE ? ESCAPE '\' OR EXISTS(SELECT 1 FROM track_tags tt WHERE tt.track_id=t.id AND tt.value LIKE ? ESCAPE '\'))`)
		args = append(args, pat, pat)
	}
	if len(where) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(where, " AND "), args
}

func trackOrderSQL(f TrackFilter) string {
	expr := "t.rel_path"
	switch f.Sort {
	case "title":
		expr = "COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='title' ORDER BY updated_ns DESC,id LIMIT 1),'') COLLATE NOCASE"
	case "artist":
		expr = "COALESCE((SELECT group_concat(value,'" + "\x1f" + "') FROM track_tags WHERE track_id=t.id AND field='artist' ORDER BY id),'') COLLATE NOCASE"
	case "album":
		expr = "COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='album' ORDER BY updated_ns DESC,id LIMIT 1),'') COLLATE NOCASE"
	case "year":
		expr = "COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='year' ORDER BY updated_ns DESC,id LIMIT 1),'') COLLATE NOCASE"
	case "mtime":
		expr = "t.mtime_ns"
	case "size":
		expr = "t.size"
	case "duration_ms":
		expr = "t.duration_ms"
	case "format":
		expr = "t.format"
	case "state":
		expr = "t.state"
	}
	dir := "ASC"
	if strings.EqualFold(f.Order, "desc") {
		dir = "DESC"
	}
	return expr + " " + dir + ", t.rel_path ASC, t.id ASC"
}

func (s *Store) ListTracks(ctx context.Context, f TrackFilter) ([]TrackItem, int64, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 100
	}
	if f.PageSize > 200 {
		f.PageSize = 200
	}
	where, args := trackWhere(f)
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tracks t"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	// List query uses the same FROM/JOIN as trackSelect but substitutes
	// correlated tag lookups only after WHERE has selected at most a page.
	q := `SELECT t.id,t.root_id,r.path,t.rel_path,t.format,t.duration_ms,t.size,t.mtime_ns,t.file_sig,t.state,t.state_reason,
	 t.cover_state,t.lyrics_state,COALESCE(t.album_id,0),
	 COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='title' ORDER BY updated_ns DESC,id LIMIT 1),''),
	 COALESCE((SELECT group_concat(value,'` + "\x1f" + `') FROM track_tags WHERE track_id=t.id AND field='artist' ORDER BY id),''),
	 COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='album' ORDER BY updated_ns DESC,id LIMIT 1),''),
	 COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='year' ORDER BY updated_ns DESC,id LIMIT 1),''),
	 COALESCE((SELECT value FROM track_tags WHERE track_id=t.id AND field='genre' ORDER BY updated_ns DESC,id LIMIT 1),'')
	 FROM tracks t JOIN roots r ON r.id=t.root_id` + where + ` ORDER BY ` + trackOrderSQL(f) + ` LIMIT ? OFFSET ?`
	args2 := append(append([]any{}, args...), f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := s.db.QueryContext(ctx, q, args2...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []TrackItem
	for rows.Next() {
		var t TrackItem
		var artists string
		if err := rows.Scan(&t.ID, &t.RootID, &t.RootPath, &t.RelPath, &t.Format, &t.DurationMS, &t.Size, &t.MtimeNS, &t.FileSig, &t.State, &t.StateReason,
			&t.CoverState, &t.LyricsState, &t.AlbumID, &t.Title, &artists, &t.Album, &t.Year, &t.Genre); err != nil {
			return nil, 0, err
		}
		if artists != "" {
			t.Artists = strings.Split(artists, "\x1f")
		} else {
			t.Artists = []string{}
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

// ListDirs returns distinct relative directories under a root, capped.
func (s *Store) ListDirs(ctx context.Context, rootID int64, limit int) ([]string, error) {
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	q := `SELECT rel_path FROM tracks`
	var args []any
	if rootID > 0 {
		q += ` WHERE root_id=?`
		args = append(args, rootID)
	}
	q += ` ORDER BY rel_path`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		d := filepath.ToSlash(filepath.Dir(p))
		if d == "." || d == "" || strings.HasPrefix(filepath.Base(d), ".") {
			continue
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Include parent dirs so a picker can expand a tree; trim prefix dirs
	// already implied, and cap at limit after sorting.
	set := map[string]bool{}
	for _, d := range out {
		parts := strings.Split(d, "/")
		for i := 1; i <= len(parts); i++ {
			set[strings.Join(parts[:i], "/")] = true
		}
	}
	out = out[:0]
	for d := range set {
		out = append(out, d)
	}
	sortStrings(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

// --- candidates -----------------------------------------------------------

func (s *Store) InsertCandidate(ctx context.Context, c Candidate) (int64, error) {
	if c.Kind == "" {
		c.Kind = "tags"
	}
	if c.CreatedNS == 0 {
		c.CreatedNS = nowNS()
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO candidates(track_id,kind,provider,provider_id,score,detail_json,provider_url,rule_sha,created_ns)
		VALUES(?,?,?,?,?,?,?,?,?)`, c.TrackID, c.Kind, c.Provider, c.ProviderID, c.Score, c.DetailJSON, c.ProviderURL, c.RuleSHA, c.CreatedNS)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) CandidatesForTrack(ctx context.Context, trackID int64) ([]Candidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,track_id,kind,provider,provider_id,score,detail_json,provider_url,rule_sha,rejected,reject_reason,created_ns
		FROM candidates WHERE track_id=? ORDER BY created_ns DESC,id DESC`, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Candidate
	for rows.Next() {
		var c Candidate
		var rej int
		if err := rows.Scan(&c.ID, &c.TrackID, &c.Kind, &c.Provider, &c.ProviderID, &c.Score, &c.DetailJSON, &c.ProviderURL, &c.RuleSHA, &rej, &c.RejectReason, &c.CreatedNS); err != nil {
			return nil, err
		}
		c.Rejected = rej != 0
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetCandidate(ctx context.Context, id int64) (Candidate, error) {
	var c Candidate
	var rej int
	err := s.db.QueryRowContext(ctx, `SELECT id,track_id,kind,provider,provider_id,score,detail_json,provider_url,rule_sha,rejected,reject_reason,created_ns
		FROM candidates WHERE id=?`, id).Scan(&c.ID, &c.TrackID, &c.Kind, &c.Provider, &c.ProviderID, &c.Score, &c.DetailJSON, &c.ProviderURL, &c.RuleSHA, &rej, &c.RejectReason, &c.CreatedNS)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	c.Rejected = rej != 0
	return c, err
}

// UpdateCandidateDetail refreshes derived review data (for example a lyrics
// preview) without changing the candidate's identity or score.
func (s *Store) UpdateCandidateDetail(ctx context.Context, id int64, detailJSON string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE candidates SET detail_json=? WHERE id=?`, detailJSON, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteCandidatesForTrack(ctx context.Context, trackID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM candidates WHERE track_id=?", trackID)
	return err
}

// --- jobs -----------------------------------------------------------------

func (s *Store) EnqueueJob(ctx context.Context, kind, payload string, priority int64, requestedBy string) (Job, error) {
	if payload == "" {
		payload = "{}"
	}
	ns := nowNS()
	res, err := s.db.ExecContext(ctx, `INSERT INTO jobs(kind,state,payload_json,priority,requested_by,created_ns)
		VALUES(?,?,?,?,?,?)`, kind, "queued", payload, priority, requestedBy, ns)
	if err != nil {
		return Job{}, err
	}
	id, _ := res.LastInsertId()
	return s.GetJob(ctx, id)
}

func (s *Store) GetJob(ctx context.Context, id int64) (Job, error) {
	var j Job
	err := s.db.QueryRowContext(ctx, `SELECT id,kind,state,payload_json,priority,requested_by,attempts,next_run_ns,lease_until_ns,last_error,result_json,created_ns
		FROM jobs WHERE id=?`, id).Scan(&j.ID, &j.Kind, &j.State, &j.PayloadJSON, &j.Priority, &j.RequestedBy, &j.Attempts, &j.NextRunNS, &j.LeaseUntilNS, &j.LastError, &j.ResultJSON, &j.CreatedNS)
	if errors.Is(err, sql.ErrNoRows) {
		return j, ErrNotFound
	}
	return j, err
}

func (s *Store) ListJobs(ctx context.Context, state, kind string, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 50
	}
	q := `SELECT id,kind,state,payload_json,priority,requested_by,attempts,next_run_ns,lease_until_ns,last_error,result_json,created_ns FROM jobs`
	var where []string
	var args []any
	if state != "" {
		where = append(where, "state=?")
		args = append(args, state)
	}
	if kind != "" {
		where = append(where, "kind=?")
		args = append(args, kind)
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.Kind, &j.State, &j.PayloadJSON, &j.Priority, &j.RequestedBy, &j.Attempts, &j.NextRunNS, &j.LeaseUntilNS, &j.LastError, &j.ResultJSON, &j.CreatedNS); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// ClaimNextJob atomically moves the highest-priority queued job to running.
// The worker is single-instance via flock, so no lease renewal is needed for
// correctness; lease_until_ns is recorded for visibility/recovery.
func (s *Store) ClaimNextJob(ctx context.Context) (Job, error) {
	for {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return Job{}, err
		}
		var id int64
		err = tx.QueryRowContext(ctx, `SELECT id FROM jobs WHERE state='queued' AND next_run_ns<=? ORDER BY priority DESC,created_ns,id LIMIT 1`, nowNS()).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			tx.Rollback()
			return Job{}, ErrNotFound
		}
		if err != nil {
			tx.Rollback()
			return Job{}, err
		}
		ns := nowNS()
		res, err := tx.ExecContext(ctx, `UPDATE jobs SET state='running',attempts=attempts+1,lease_until_ns=? WHERE id=? AND state='queued'`, ns+int64(10*time.Minute), id)
		if err != nil {
			tx.Rollback()
			return Job{}, err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			tx.Rollback()
			continue
		}
		j, err := getJobTx(ctx, tx, id)
		if err != nil {
			tx.Rollback()
			return Job{}, err
		}
		if err := tx.Commit(); err != nil {
			return Job{}, err
		}
		return j, nil
	}
}

func getJobTx(ctx context.Context, tx *sql.Tx, id int64) (Job, error) {
	var j Job
	err := tx.QueryRowContext(ctx, `SELECT id,kind,state,payload_json,priority,requested_by,attempts,next_run_ns,lease_until_ns,last_error,result_json,created_ns
		FROM jobs WHERE id=?`, id).Scan(&j.ID, &j.Kind, &j.State, &j.PayloadJSON, &j.Priority, &j.RequestedBy, &j.Attempts, &j.NextRunNS, &j.LeaseUntilNS, &j.LastError, &j.ResultJSON, &j.CreatedNS)
	return j, err
}

func (s *Store) SetJobState(ctx context.Context, id int64, state, errMsg string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE jobs SET state=?,last_error=? WHERE id=?", state, errMsg, id)
	return err
}

// SetJobResult stores a compact machine-readable result used by the UI to
// correlate a finished job with ledger decisions and verify_state.
func (s *Store) SetJobResult(ctx context.Context, id int64, result string) error {
	if result == "" {
		result = "{}"
	}
	_, err := s.db.ExecContext(ctx, "UPDATE jobs SET result_json=? WHERE id=?", result, id)
	return err
}

func (s *Store) FinishJob(ctx context.Context, id int64, state, errMsg string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE jobs SET state=?,last_error=?,lease_until_ns=0 WHERE id=?", state, errMsg, id)
	return err
}

// --- runs -----------------------------------------------------------------

func (s *Store) CreateRun(ctx context.Context, trigger string, budget int64) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO runs(started_ns,trigger,budget) VALUES(?,?,?)`, nowNS(), trigger, budget)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) FinishRun(ctx context.Context, r Run) error {
	_, err := s.db.ExecContext(ctx, `UPDATE runs SET finished_ns=?,requests=?,written=?,verified=?,verify_failed=?,rolled_back=?,restore_failed=?,errors=?,exit_state=?,detail=? WHERE id=?`,
		nowNS(), r.Requests, r.Written, r.Verified, r.VerifyFailed, r.RolledBack, r.RestoreFailed, r.Errors, r.ExitState, r.Detail, r.ID)
	return err
}

func (s *Store) GetRun(ctx context.Context, id int64) (Run, error) {
	var r Run
	var dry int
	err := s.db.QueryRowContext(ctx, `SELECT id,started_ns,finished_ns,trigger,dry_run,budget,requests,written,verified,verify_failed,rolled_back,restore_failed,errors,exit_state,detail FROM runs WHERE id=?`, id).
		Scan(&r.ID, &r.StartedNS, &r.FinishedNS, &r.Trigger, &dry, &r.Budget, &r.Requests, &r.Written, &r.Verified, &r.VerifyFailed, &r.RolledBack, &r.RestoreFailed, &r.Errors, &r.ExitState, &r.Detail)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	r.DryRun = dry != 0
	return r, err
}

func (s *Store) ListRuns(ctx context.Context, limit int) ([]Run, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,started_ns,finished_ns,trigger,dry_run,budget,requests,written,verified,verify_failed,rolled_back,restore_failed,errors,exit_state,detail FROM runs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		var r Run
		var dry int
		if err := rows.Scan(&r.ID, &r.StartedNS, &r.FinishedNS, &r.Trigger, &dry, &r.Budget, &r.Requests, &r.Written, &r.Verified, &r.VerifyFailed, &r.RolledBack, &r.RestoreFailed, &r.Errors, &r.ExitState, &r.Detail); err != nil {
			return nil, err
		}
		r.DryRun = dry != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SaveRunProvider(ctx context.Context, rp RunProvider) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO run_providers(run_id,provider,rule_sha,requests,errors,schema_errors,last_error) VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(run_id,provider) DO UPDATE SET rule_sha=excluded.rule_sha,requests=excluded.requests,errors=excluded.errors,schema_errors=excluded.schema_errors,last_error=excluded.last_error`,
		rp.RunID, rp.Provider, rp.RuleSHA, rp.Requests, rp.Errors, rp.SchemaErrors, rp.LastError)
	return err
}

// --- decisions / intents --------------------------------------------------

func (s *Store) InsertDecision(ctx context.Context, d Decision) (int64, error) {
	if d.AppliedNS == 0 {
		d.AppliedNS = nowNS()
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO decisions(track_id,action,field,old_value,new_value,old_source,provider,candidate_id,rule_sha,applied_ns,verify_state,verify_detail,backup_ref,undo_state,run_id)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullID(d.TrackID), d.Action, d.Field, d.OldValue, d.NewValue, d.OldSource, d.Provider, nullID(d.CandidateID), d.RuleSHA, d.AppliedNS, d.VerifyState, d.VerifyDetail, d.BackupRef, d.UndoState, d.RunID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

func (s *Store) UpdateDecisionVerify(ctx context.Context, id int64, state, detail string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE decisions SET verify_state=?,verify_detail=? WHERE id=?", state, detail, id)
	return err
}

func (s *Store) DecisionsForTrack(ctx context.Context, trackID int64) ([]Decision, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,COALESCE(track_id,0),action,field,old_value,new_value,old_source,provider,COALESCE(candidate_id,0),rule_sha,applied_ns,verify_state,verify_detail,backup_ref,undo_state,run_id
		FROM decisions WHERE track_id=? ORDER BY applied_ns DESC,id DESC`, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Decision
	for rows.Next() {
		var d Decision
		if err := rows.Scan(&d.ID, &d.TrackID, &d.Action, &d.Field, &d.OldValue, &d.NewValue, &d.OldSource, &d.Provider, &d.CandidateID, &d.RuleSHA, &d.AppliedNS, &d.VerifyState, &d.VerifyDetail, &d.BackupRef, &d.UndoState, &d.RunID); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) GetDecision(ctx context.Context, id int64) (Decision, error) {
	var d Decision
	err := s.db.QueryRowContext(ctx, `SELECT id,COALESCE(track_id,0),action,field,old_value,new_value,old_source,provider,COALESCE(candidate_id,0),rule_sha,applied_ns,verify_state,verify_detail,backup_ref,undo_state,run_id
		FROM decisions WHERE id=?`, id).Scan(&d.ID, &d.TrackID, &d.Action, &d.Field, &d.OldValue, &d.NewValue, &d.OldSource, &d.Provider, &d.CandidateID, &d.RuleSHA, &d.AppliedNS, &d.VerifyState, &d.VerifyDetail, &d.BackupRef, &d.UndoState, &d.RunID)
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

func (s *Store) MarkDecisionsUndoneByBackup(ctx context.Context, backupRef string) error {
	if backupRef == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, "UPDATE decisions SET undo_state='undone' WHERE backup_ref=?", backupRef)
	return err
}

func (s *Store) MarkDecisionUndone(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE decisions SET undo_state='undone' WHERE id=?", id)
	return err
}

// InsertIntent records a write intent before any target file is replaced.
func (s *Store) InsertIntent(ctx context.Context, in Intent) (int64, error) {
	ns := nowNS()
	res, err := s.db.ExecContext(ctx, `INSERT INTO write_intents(track_id,target_path,kind,job_id,decision_id,backup_path,original_absent,audio_hash_before,audio_hash_after,old_sha256,new_sha256,state,created_ns,updated_ns)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullID(in.TrackID), in.TargetPath, in.Kind, in.JobID, in.DecisionID, in.BackupPath, boolInt(in.OriginalAbsent), in.AudioHashBefore, in.AudioHashAfter, in.OldSHA256, in.NewSHA256, in.State, ns, ns)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateIntent(ctx context.Context, id int64, state, backupPath, hashAfter string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE write_intents SET state=?,backup_path=CASE WHEN ?<>'' THEN ? ELSE backup_path END,
		audio_hash_after=CASE WHEN ?<>'' THEN ? ELSE audio_hash_after END,updated_ns=? WHERE id=?`,
		state, backupPath, backupPath, hashAfter, hashAfter, nowNS(), id)
	return err
}

func (s *Store) PendingIntents(ctx context.Context) ([]Intent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,COALESCE(track_id,0),target_path,kind,job_id,decision_id,backup_path,original_absent,audio_hash_before,audio_hash_after,old_sha256,new_sha256,state,created_ns,updated_ns
		FROM write_intents WHERE state NOT IN ('verified','rolled_back','restore_failed','finished','failed_cleanup','external_conflict') ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Intent
	for rows.Next() {
		var in Intent
		var absent int
		if err := rows.Scan(&in.ID, &in.TrackID, &in.TargetPath, &in.Kind, &in.JobID, &in.DecisionID, &in.BackupPath, &absent, &in.AudioHashBefore, &in.AudioHashAfter, &in.OldSHA256, &in.NewSHA256, &in.State, &in.CreatedNS, &in.UpdatedNS); err != nil {
			return nil, err
		}
		in.OriginalAbsent = absent != 0
		out = append(out, in)
	}
	return out, rows.Err()
}

// --- provider health / cache ---------------------------------------------

func (s *Store) UpsertProvider(ctx context.Context, h ProviderHealth) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO provider_health(provider,enabled,rule_sha,rule_path,status,last_run_ns,last_ok_ns,last_error,consecutive_failures,breaker_until_ns,requests,errors,schema_errors)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(provider) DO UPDATE SET enabled=excluded.enabled,rule_sha=excluded.rule_sha,rule_path=excluded.rule_path,
		status=excluded.status,last_run_ns=excluded.last_run_ns,last_ok_ns=excluded.last_ok_ns,last_error=excluded.last_error,
		consecutive_failures=excluded.consecutive_failures,breaker_until_ns=excluded.breaker_until_ns,requests=excluded.requests,
		errors=excluded.errors,schema_errors=excluded.schema_errors`,
		h.Provider, boolInt(h.Enabled), h.RuleSHA, h.RulePath, h.Status, h.LastRunNS, h.LastOKNS, h.LastError, h.ConsecutiveFailures, h.BreakerUntilNS, h.Requests, h.Errors, h.SchemaErrors)
	return err
}

func (s *Store) GetProviderHealth(ctx context.Context, provider string) (ProviderHealth, error) {
	var h ProviderHealth
	var en int
	err := s.db.QueryRowContext(ctx, `SELECT provider,enabled,rule_sha,rule_path,status,last_run_ns,last_ok_ns,last_error,consecutive_failures,breaker_until_ns,requests,errors,schema_errors FROM provider_health WHERE provider=?`, provider).
		Scan(&h.Provider, &en, &h.RuleSHA, &h.RulePath, &h.Status, &h.LastRunNS, &h.LastOKNS, &h.LastError, &h.ConsecutiveFailures, &h.BreakerUntilNS, &h.Requests, &h.Errors, &h.SchemaErrors)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	h.Enabled = en != 0
	return h, err
}

func (s *Store) ListProviderHealth(ctx context.Context) ([]ProviderHealth, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT provider,enabled,rule_sha,rule_path,status,last_run_ns,last_ok_ns,last_error,consecutive_failures,breaker_until_ns,requests,errors,schema_errors FROM provider_health ORDER BY provider`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProviderHealth
	for rows.Next() {
		var h ProviderHealth
		var en int
		if err := rows.Scan(&h.Provider, &en, &h.RuleSHA, &h.RulePath, &h.Status, &h.LastRunNS, &h.LastOKNS, &h.LastError, &h.ConsecutiveFailures, &h.BreakerUntilNS, &h.Requests, &h.Errors, &h.SchemaErrors); err != nil {
			return nil, err
		}
		h.Enabled = en != 0
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) GetProviderCache(ctx context.Context, key string, now int64) (bodyPath string, expiresNS int64, ok bool, err error) {
	var exp int64
	err = s.db.QueryRowContext(ctx, `SELECT body_path,expires_ns FROM provider_cache WHERE url_key=? AND expires_ns>?`, key, now).Scan(&bodyPath, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, false, nil
	}
	if err != nil {
		return "", 0, false, err
	}
	return bodyPath, exp, true, nil
}

func (s *Store) PutProviderCache(ctx context.Context, key, provider, etag, bodyPath string, fetchedNS, expiresNS int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO provider_cache(url_key,provider,etag,body_path,fetched_ns,expires_ns) VALUES(?,?,?,?,?,?)
		ON CONFLICT(url_key) DO UPDATE SET provider=excluded.provider,etag=excluded.etag,body_path=excluded.body_path,fetched_ns=excluded.fetched_ns,expires_ns=excluded.expires_ns`,
		key, provider, etag, bodyPath, fetchedNS, expiresNS)
	return err
}

// --- notice / stats_daily -------------------------------------------------

func (s *Store) NoticeAck(ctx context.Context) (version string, acceptedNS int64, via, remote string, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT version,accepted_ns,accepted_via,remote FROM notice_ack WHERE id=1`).Scan(&version, &acceptedNS, &via, &remote)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, "", "", false, nil
	}
	if err != nil {
		return "", 0, "", "", false, err
	}
	return version, acceptedNS, via, remote, true, nil
}

// AcceptNotice inserts the single global acknowledgement once and never
// rewrites its timestamp/version on repeated calls.
func (s *Store) AcceptNotice(ctx context.Context, version, via, remote string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO notice_ack(id,version,accepted_ns,accepted_via,remote) VALUES(1,?,?,?,?)`, version, nowNS(), via, remote)
	return err
}

func (s *Store) SaveStatsDaily(ctx context.Context, day string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO stats_daily(day,payload_json) VALUES(?,?)
		ON CONFLICT(day) DO UPDATE SET payload_json=excluded.payload_json`, day, string(b))
	return err
}

func (s *Store) ListStatsDaily(ctx context.Context, limit int) ([]StatDaily, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.QueryContext(ctx, `SELECT day,payload_json FROM (
		SELECT day,payload_json FROM stats_daily ORDER BY day DESC LIMIT ?) ORDER BY day ASC`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StatDaily
	for rows.Next() {
		var d StatDaily
		var raw string
		if err := rows.Scan(&d.Day, &raw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(raw), &d.Data)
		out = append(out, d)
	}
	return out, rows.Err()
}

// Stats aggregates the dashboard directly from SQL. It never reads library
// files and never fabricates zeroes for absent history.
type StatsOptions struct {
	WorkerAvailable bool
}

func (s *Store) Stats(ctx context.Context, opt StatsOptions) (Stats, error) {
	st := Stats{GeneratedNS: nowNS(), TagCoverage: map[string]Coverage{}}
	st.Worker.Available = opt.WorkerAvailable
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tracks").Scan(&st.TrackCount); err != nil {
		return st, err
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM albums").Scan(&st.AlbumCount); err != nil {
		return st, err
	}
	st.Scanned = st.TrackCount > 0
	fields := []string{"title", "artist", "album", "year", "genre", "album_artist", "track_number", "disc_number"}
	counts := map[string]int64{}
	rows, err := s.db.QueryContext(ctx, `SELECT field,COUNT(DISTINCT track_id) FROM track_tags WHERE value<>'' GROUP BY field`)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var f string
		var n int64
		if err := rows.Scan(&f, &n); err != nil {
			rows.Close()
			return st, err
		}
		counts[f] = n
	}
	rows.Close()
	for _, f := range fields {
		c := Coverage{Have: counts[f], Total: st.TrackCount}
		if c.Total > 0 {
			c.Percent = math.Round(float64(c.Have)*10000/float64(c.Total)) / 100
		}
		st.TagCoverage[f] = c
	}
	var trackTotal, coverHave, coverEmb, coverExt, lyrHave, lyrEmb, lyrExt, lyrPlain int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN cover_external=1 OR cover_embedded=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN cover_embedded=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN cover_external=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN lyrics_external=1 OR lyrics_embedded=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN lyrics_embedded=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN lyrics_external=1 THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN lyrics_plain=1 THEN 1 ELSE 0 END),0)
		FROM tracks`).Scan(&trackTotal, &coverHave, &coverEmb, &coverExt, &lyrHave, &lyrEmb, &lyrExt, &lyrPlain); err != nil {
		return st, err
	}
	st.Cover.TracksTotal = trackTotal
	st.Cover.TracksHave = coverHave
	st.Cover.EmbeddedTracks = coverEmb
	st.Cover.ExternalTracks = coverExt
	// lyrHave already counts tracks with embedded or external lyrics.
	// lyrics_plain is a strict subset of embedded (no timeline), so adding it
	// again double-counted and could push coverage above 100%.
	st.Lyrics.Have = lyrHave
	st.Lyrics.Embedded = lyrEmb
	st.Lyrics.External = lyrExt
	if st.Cover.TracksTotal > 0 {
		st.Cover.TracksPercent = math.Round(float64(st.Cover.TracksHave)*10000/float64(st.Cover.TracksTotal)) / 100
	}
	var ab, ah int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN cover_state IN ('external','embedded') THEN 1 ELSE 0 END),0) FROM albums`).Scan(&ab, &ah); err != nil {
		return st, err
	}
	st.Cover.AlbumsTotal = ab
	st.Cover.AlbumsHave = ah
	if ab > 0 {
		st.Cover.AlbumsPercent = math.Round(float64(ah)*10000/float64(ab)) / 100
	}
	st.Lyrics.Total = st.TrackCount
	st.Lyrics.PlainOnly = lyrPlain
	if st.Lyrics.Total > 0 {
		st.Lyrics.Percent = math.Round(float64(st.Lyrics.Have)*10000/float64(st.Lyrics.Total)) / 100
	}
	states := []string{"new", "queued", "matched_auto", "needs_review", "no_match", "error", "blacklisted"}
	st.States = map[string]int64{}
	for _, state := range states {
		st.States[state] = 0
	}
	rows, err = s.db.QueryContext(ctx, `SELECT state,COUNT(*) FROM tracks GROUP BY state`)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var state string
		var n int64
		if err := rows.Scan(&state, &n); err != nil {
			rows.Close()
			return st, err
		}
		st.States[state] = n
	}
	rows.Close()
	if err := s.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN verify_state='verified' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verify_state='rolled_back' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verify_state='restore_failed' THEN 1 ELSE 0 END),0) FROM decisions`).
		Scan(&st.Verification.Verified, &st.Verification.RolledBack, &st.Verification.RestoreFailed); err != nil {
		return st, err
	}
	now := time.Now()
	startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixNano()
	start7 := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -6).UnixNano()
	if err := s.fillWrites(ctx, startToday, &st.Writes.Today); err != nil {
		return st, err
	}
	if err := s.fillWrites(ctx, start7, &st.Writes.Last7Days); err != nil {
		return st, err
	}
	jobStates := []string{"queued", "running", "verifying", "done", "failed", "canceled"}
	st.Jobs = map[string]int64{}
	for _, js := range jobStates {
		st.Jobs[js] = 0
	}
	rows, err = s.db.QueryContext(ctx, `SELECT state,COUNT(*) FROM jobs GROUP BY state`)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var state string
		var n int64
		if err := rows.Scan(&state, &n); err != nil {
			rows.Close()
			return st, err
		}
		st.Jobs[state] = n
	}
	rows.Close()
	st.Worker.RunningJobs = st.Jobs["running"] + st.Jobs["verifying"]
	st.Worker.Running = st.Worker.RunningJobs > 0
	// Sources
	hrows, err := s.ListProviderHealth(ctx)
	if err != nil {
		return st, err
	}
	st.Sources.Items = hrows
	st.Sources.Total = int64(len(hrows))
	for _, h := range hrows {
		if h.Enabled {
			st.Sources.Enabled++
		}
		if h.Status == "rule_error" || h.Status == "schema_error" || h.Status == "degraded" {
			st.Sources.RuleErrors++
		}
	}
	runs, err := s.ListRuns(ctx, 10)
	if err != nil {
		return st, err
	}
	st.RecentRuns = runs
	if len(runs) > 0 {
		st.Worker.LastRunNS = runs[0].StartedNS
		if runs[0].Errors > 0 || runs[0].ExitState == "failed" || runs[0].ExitState == "partial" {
			st.Worker.LastError = runs[0].Detail
		}
	}
	sd, err := s.ListStatsDaily(ctx, 30)
	if err != nil {
		return st, err
	}
	st.StatsDaily = sd
	st.HasTrends = len(sd) > 0
	return st, nil
}

func (s *Store) fillWrites(ctx context.Context, sinceNS int64, w *WriteCounts) error {
	err := s.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN verify_state='verified' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verify_state IN ('rolled_back','restore_failed') THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verify_state='rolled_back' THEN 1 ELSE 0 END),0)
		FROM decisions WHERE applied_ns>=?`, sinceNS).Scan(&w.Written, &w.Failed, &w.VerifyFailed)
	return err
}

// TouchTrack advances last_seen for an unchanged file during an incremental scan.
func (s *Store) TouchTrack(ctx context.Context, trackID int64, seenNS int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE tracks SET last_seen_ns=? WHERE id=?", seenNS, trackID)
	return err
}

// UpdateExternalSidecars refreshes only external cover/lyrics presence and the
// effective state; embedded facts are preserved because they cannot change
// without the audio file's signature changing.
func (s *Store) UpdateExternalSidecars(ctx context.Context, trackID int64, coverExternal, lyricsExternal bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tracks SET
		cover_external=?, lyrics_external=?,
		cover_state=CASE WHEN ?=1 THEN 'external' WHEN cover_embedded=1 THEN 'embedded' ELSE 'missing' END,
		lyrics_state=CASE WHEN ?=1 THEN 'external'
			WHEN lyrics_embedded=1 AND lyrics_plain=0 THEN 'embedded'
			WHEN lyrics_embedded=1 THEN 'plain_only' ELSE 'missing' END
		WHERE id=?`,
		boolInt(coverExternal), boolInt(lyricsExternal), boolInt(coverExternal), boolInt(lyricsExternal), trackID)
	return err
}

// UpdateTrackFileFacts records filesystem facts after a successful write
// without changing the workflow state.
func (s *Store) UpdateTrackFileFacts(ctx context.Context, trackID int64, fileSig string, mtimeNS, size, inode int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tracks SET file_sig=?,mtime_ns=?,size=?,inode=? WHERE id=?`, fileSig, mtimeNS, size, inode, trackID)
	return err
}

// UpdateTrackEmbeddedFact refreshes effective cover/lyrics state after an
// embedded asset is written into the audio tag. Sidecar presence continues to
// win when both exist, matching the scanner/UI priority.
func (s *Store) UpdateTrackEmbeddedFact(ctx context.Context, trackID int64, kind string, present bool) error {
	if kind == "cover" {
		_, err := s.db.ExecContext(ctx, `UPDATE tracks SET cover_embedded=?,
			cover_state=CASE WHEN cover_external=1 THEN 'external' WHEN ?=1 THEN 'embedded' ELSE 'missing' END WHERE id=?`,
			boolInt(present), boolInt(present), trackID)
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE tracks SET lyrics_embedded=?,lyrics_plain=0,
		lyrics_state=CASE WHEN lyrics_external=1 THEN 'external' WHEN ?=1 THEN 'embedded' ELSE 'missing' END WHERE id=?`,
		boolInt(present), boolInt(present), trackID)
	return err
}

// UpdateTrackSidecarFact refreshes effective cover/lyrics state after a
// sidecar is written or removed. Embedded facts remain authoritative for the
// fallback state.
func (s *Store) UpdateTrackSidecarFact(ctx context.Context, trackID int64, kind string, present bool) error {
	if kind == "cover" {
		_, err := s.db.ExecContext(ctx, `UPDATE tracks SET cover_external=?,
			cover_state=CASE WHEN ?=1 THEN 'external' WHEN cover_embedded=1 THEN 'embedded' ELSE 'missing' END WHERE id=?`,
			boolInt(present), boolInt(present), trackID)
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE tracks SET lyrics_external=?,
		lyrics_state=CASE WHEN ?=1 THEN 'external' WHEN lyrics_embedded=1 AND lyrics_plain=0 THEN 'embedded' WHEN lyrics_embedded=1 THEN 'plain_only' ELSE 'missing' END WHERE id=?`,
		boolInt(present), boolInt(present), trackID)
	return err
}

func (s *Store) MarkDecisionUndoFailed(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE decisions SET undo_state='failed' WHERE id=?", id)
	return err
}

func (s *Store) UpdateCandidate(ctx context.Context, c Candidate) error {
	_, err := s.db.ExecContext(ctx, `UPDATE candidates SET provider_id=?,score=?,detail_json=?,provider_url=?,rule_sha=? WHERE id=?`,
		c.ProviderID, c.Score, c.DetailJSON, c.ProviderURL, c.RuleSHA, c.ID)
	return err
}

func (s *Store) RejectCandidate(ctx context.Context, id int64, reason string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE candidates SET rejected=1,reject_reason=? WHERE id=?`, reason, id)
	return err
}

// RejectTrack applies a track-level review rejection: future automatic
// scraping is suppressed persistently (the column survives rescans), the
// track stays in needs_review, and remaining candidates are marked rejected.
// It never touches audio; already-written fields must be undone separately.
func (s *Store) RejectTrack(ctx context.Context, trackID int64, reason string) error {
	if strings.TrimSpace(reason) == "" {
		reason = "track_rejected"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE candidates SET rejected=1,reject_reason=? WHERE track_id=? AND rejected=0`, reason, trackID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE tracks SET auto_suppressed=1,state='blacklisted',state_reason='track_rejected' WHERE id=?`, trackID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// SetTrackAutoSuppressed marks a track as no longer eligible for automatic
// scraping without changing candidate rows. Candidate rejection uses this so
// the track page can render the rejected state immediately and rescans cannot
// make the track eligible again.
func (s *Store) SetTrackAutoSuppressed(ctx context.Context, trackID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE tracks SET auto_suppressed=1 WHERE id=?`, trackID)
	return err
}

// TrackAutoBlocked reports whether automatic scraping must skip this track,
// either because a candidate was rejected or because the user rejected the
// track itself. It is checked before track selection and before per-track
// automatic writes.
func (s *Store) TrackAutoBlocked(ctx context.Context, trackID int64) (bool, error) {
	var suppressed, rejected int
	err := s.db.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT auto_suppressed FROM tracks WHERE id=?),0),
		EXISTS(SELECT 1 FROM candidates WHERE track_id=? AND rejected=1)`, trackID, trackID).Scan(&suppressed, &rejected)
	return suppressed != 0 || rejected != 0, err
}

// TrackHasRejectedCandidate reports whether any candidate of this track was
// explicitly rejected. Such a track is parked for review and must not be
// auto-scraped again by the cron/global scrape path, including after a rescan
// resets its file signature/state.
func (s *Store) TrackHasRejectedCandidate(ctx context.Context, trackID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM candidates WHERE track_id=? AND rejected=1`, trackID).Scan(&n)
	return n > 0, err
}

// CandidateRejected reports whether this exact (track, provider, provider_id)
// was rejected by the user, so later runs do not offer it again.
func (s *Store) CandidateRejected(ctx context.Context, trackID int64, provider, providerID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM candidates WHERE track_id=? AND provider=? AND provider_id=? AND rejected=1`, trackID, provider, providerID).Scan(&n)
	return n > 0, err
}

func (s *Store) SetProviderID(ctx context.Context, trackID int64, provider, entity, providerID, ruleSHA string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO provider_ids(track_id,provider,entity,provider_id,matched_ns,rule_sha) VALUES(?,?,?,?,?,?)
		ON CONFLICT(track_id,provider,entity) DO UPDATE SET provider_id=excluded.provider_id,matched_ns=excluded.matched_ns,rule_sha=excluded.rule_sha`,
		trackID, provider, entity, providerID, nowNS(), ruleSHA)
	return err
}

// DirectoryHasMultipleAlbums guards automatic cover writes: a single cover.*
// in a directory shared by two album keys would leak one album's art to the
// other, so automatic cover writes skip that directory.
func (s *Store) DirectoryHasMultipleAlbums(ctx context.Context, rootID int64, dir string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT COALESCE(album_id,0)) FROM tracks WHERE root_id=? AND (
		rel_path LIKE ? ESCAPE '\' )`, rootID, escapeLike(dir)+"/%").Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 1, nil
}

// RecoverInterruptedJobs is called at worker startup. Running write jobs are
// failed visibly (they may have hit the middle of a write); with the singleton
// worker there is no other process to complete them. Non-write jobs are
// requeued.
func (s *Store) RecoverInterruptedJobs(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET state='queued',lease_until_ns=0,last_error='requeued_after_worker_interruption' WHERE state IN ('running','verifying') AND kind IN ('scan','scrape','provider_test')`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	res2, err := s.db.ExecContext(ctx, `UPDATE jobs SET state='failed',lease_until_ns=0,last_error='worker_interrupted' WHERE state IN ('running','verifying') AND kind NOT IN ('scan','scrape','provider_test')`)
	if err != nil {
		return n, err
	}
	n2, _ := res2.RowsAffected()
	return n + n2, nil
}

type ProviderID struct {
	Provider   string `json:"provider"`
	Entity     string `json:"entity"`
	ProviderID string `json:"provider_id"`
	MatchedNS  int64  `json:"matched_ns"`
	RuleSHA    string `json:"rule_sha"`
}

func (s *Store) ProviderIDsForTrack(ctx context.Context, trackID int64) ([]ProviderID, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT provider,entity,provider_id,matched_ns,rule_sha FROM provider_ids WHERE track_id=? ORDER BY provider,entity`, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProviderID
	for rows.Next() {
		var p ProviderID
		if err := rows.Scan(&p.Provider, &p.Entity, &p.ProviderID, &p.MatchedNS, &p.RuleSHA); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// TrackCount is the global scanned-track count used for the API's scanned flag,
// independent of root/dir/filter result sets.
func (s *Store) TrackCount(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tracks").Scan(&n)
	return n, err
}

func (s *Store) CountJobs(ctx context.Context, state, kind string) (int64, error) {
	q := "SELECT COUNT(*) FROM jobs"
	var where []string
	var args []any
	if state != "" {
		where = append(where, "state=?")
		args = append(args, state)
	}
	if kind != "" {
		where = append(where, "kind=?")
		args = append(args, kind)
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	var n int64
	err := s.db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n, err
}

func (s *Store) CountRuns(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM runs").Scan(&n)
	return n, err
}

// ListDirsFor returns distinct relative directories matching the same
// root/dir/filter/q shape as ListTracks, for a stable directory picker.
func (s *Store) ListDirsFor(ctx context.Context, f TrackFilter, limit int) ([]string, error) {
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	where, args := trackWhere(f)
	q := "SELECT rel_path FROM tracks t" + where + " ORDER BY rel_path"
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[string]bool{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		d := filepath.ToSlash(filepath.Dir(p))
		if d == "." || d == "" || strings.HasPrefix(filepath.Base(d), ".") {
			continue
		}
		parts := strings.Split(d, "/")
		for i := 1; i <= len(parts); i++ {
			set[strings.Join(parts[:i], "/")] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(set))
	for d := range set {
		out = append(out, d)
	}
	sortStrings(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// SetIntentBackup records the rollback backup path right after it is created;
// the intent was already inserted before any backup/temp work.
func (s *Store) SetIntentBackup(ctx context.Context, id int64, backup string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE write_intents SET backup_path=?,state='backed_up',updated_ns=? WHERE id=?", backup, nowNS(), id)
	return err
}

// SetIntentPrepared records the temp file's full/audio hashes before the
// atomic replace. A crash after rename can then identify bytes as "ours".
func (s *Store) SetIntentPrepared(ctx context.Context, id int64, newSHA, audioAfter string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE write_intents SET new_sha256=?,audio_hash_after=?,state='prepared',updated_ns=? WHERE id=?",
		newSHA, audioAfter, nowNS(), id)
	return err
}

// PruneMissingTracks removes catalog rows for files not observed by a
// successful full/incremental walk. It is only called when the scan had no
// errors, so a permission failure cannot silently drop tracks.
func (s *Store) PruneMissingTracks(ctx context.Context, rootID, seenSinceNS int64) (int64, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM tracks WHERE root_id=? AND last_seen_ns < ?", rootID, seenSinceNS)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

type BackupRefRow struct {
	AppliedNS   int64
	VerifyState string
	BackupRef   string
}

func (s *Store) BackupRefs(ctx context.Context) ([]BackupRefRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT applied_ns,verify_state,backup_ref FROM decisions WHERE backup_ref<>'' ORDER BY applied_ns,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BackupRefRow
	for rows.Next() {
		var r BackupRefRow
		if err := rows.Scan(&r.AppliedNS, &r.VerifyState, &r.BackupRef); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ProtectedBackups returns backup paths attached to intents whose scene must
// not be cleaned automatically (restore_failed / external_conflict).
func (s *Store) ProtectedBackups(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT backup_path FROM write_intents WHERE backup_path<>'' AND state IN ('restore_failed','external_conflict')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out[p] = true
	}
	return out, rows.Err()
}

// PruneProviderCache enforces cache_max_mb by deleting the oldest fetched
// cache rows and their body files. It returns the number of removed entries.
func (s *Store) PruneProviderCache(ctx context.Context, maxBytes int64) (int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT url_key,body_path FROM provider_cache ORDER BY fetched_ns,url_key`)
	if err != nil {
		return 0, err
	}
	type ent struct {
		key, path string
		size      int64
	}
	var all []ent
	var total int64
	for rows.Next() {
		var e ent
		if err := rows.Scan(&e.key, &e.path); err != nil {
			rows.Close()
			return 0, err
		}
		if st, err := os.Stat(e.path); err == nil {
			e.size = st.Size()
			total += e.size
		}
		all = append(all, e)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if total <= maxBytes {
		return 0, nil
	}
	removed := 0
	for _, e := range all {
		if total <= maxBytes {
			break
		}
		if e.path != "" {
			if err := os.Remove(e.path); err == nil || errors.Is(err, os.ErrNotExist) {
				total -= e.size
				_, _ = s.db.ExecContext(ctx, "DELETE FROM provider_cache WHERE url_key=?", e.key)
				removed++
			}
		}
	}
	return removed, nil
}

// InsertDecisions inserts a whole ledger batch atomically. A crash can then
// leave either none or all verified decisions for one write, never a partial
// per-field set that recovery would have to guess about.
func (s *Store) InsertDecisions(ctx context.Context, ds []Decision) ([]int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var ids []int64
	for _, d := range ds {
		if d.AppliedNS == 0 {
			d.AppliedNS = nowNS()
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO decisions(track_id,action,field,old_value,new_value,old_source,provider,candidate_id,rule_sha,applied_ns,verify_state,verify_detail,backup_ref,undo_state,run_id)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			nullID(d.TrackID), d.Action, d.Field, d.OldValue, d.NewValue, d.OldSource, d.Provider, nullID(d.CandidateID), d.RuleSHA, d.AppliedNS, d.VerifyState, d.VerifyDetail, d.BackupRef, d.UndoState, d.RunID)
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

var (
	ErrProfileDefault = errors.New("catalog: default profile cannot be removed or demoted")
	ErrProfileLast    = errors.New("catalog: last profile cannot be deleted")
)

// EnsureDefaultProfile creates the first default profile or repairs a catalog
// that has profiles but none marked default. The unique partial index guards
// "at most one default" at the database level.
func (s *Store) EnsureDefaultProfile(ctx context.Context, name, dataJSON string) (Profile, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Profile{}, err
	}
	defer tx.Rollback()
	now := nowNS()
	var id int64
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM profiles`).Scan(&count); err != nil {
		return Profile{}, err
	}
	if count == 0 {
		res, err := tx.ExecContext(ctx, `INSERT INTO profiles(name,data_json,is_default,created_ns,updated_ns) VALUES(?,?,1,?,?)`, name, dataJSON, now, now)
		if err != nil {
			return Profile{}, err
		}
		id, err = res.LastInsertId()
		if err != nil {
			return Profile{}, err
		}
	} else {
		if err := tx.QueryRowContext(ctx, `SELECT id FROM profiles WHERE is_default=1 LIMIT 1`).Scan(&id); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return Profile{}, err
			}
			if err := tx.QueryRowContext(ctx, `SELECT id FROM profiles ORDER BY id LIMIT 1`).Scan(&id); err != nil {
				return Profile{}, err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE profiles SET is_default=1, updated_ns=? WHERE id=?`, now, id); err != nil {
				return Profile{}, err
			}
		}
	}
	var p Profile
	if err := tx.QueryRowContext(ctx, `SELECT id,name,data_json,is_default,created_ns,updated_ns FROM profiles WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.DataJSON, &p.IsDefault, &p.CreatedNS, &p.UpdatedNS); err != nil {
		return Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return Profile{}, err
	}
	return p, nil
}

func (s *Store) ListProfiles(ctx context.Context) ([]Profile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,data_json,is_default,created_ns,updated_ns FROM profiles ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Profile
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.ID, &p.Name, &p.DataJSON, &p.IsDefault, &p.CreatedNS, &p.UpdatedNS); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProfile(ctx context.Context, id int64) (Profile, error) {
	var p Profile
	err := s.db.QueryRowContext(ctx, `SELECT id,name,data_json,is_default,created_ns,updated_ns FROM profiles WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.DataJSON, &p.IsDefault, &p.CreatedNS, &p.UpdatedNS)
	if errors.Is(err, sql.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	return p, err
}

func (s *Store) DefaultProfile(ctx context.Context) (Profile, error) {
	var p Profile
	err := s.db.QueryRowContext(ctx, `SELECT id,name,data_json,is_default,created_ns,updated_ns FROM profiles WHERE is_default=1 LIMIT 1`).
		Scan(&p.ID, &p.Name, &p.DataJSON, &p.IsDefault, &p.CreatedNS, &p.UpdatedNS)
	if errors.Is(err, sql.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	return p, err
}

func (s *Store) CreateProfile(ctx context.Context, name, dataJSON string) (Profile, error) {
	now := nowNS()
	res, err := s.db.ExecContext(ctx, `INSERT INTO profiles(name,data_json,is_default,created_ns,updated_ns) VALUES(?,?,0,?,?)`, name, dataJSON, now, now)
	if err != nil {
		return Profile{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Profile{}, err
	}
	return s.GetProfile(ctx, id)
}

// UpdateProfile updates only provided fields. is_default=true atomically moves
// the sole default marker; is_default=false is refused for the current default
// so the catalog never ends up without a default.
func (s *Store) UpdateProfile(ctx context.Context, id int64, name *string, dataJSON *string, isDefault *bool) (Profile, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Profile{}, err
	}
	defer tx.Rollback()
	var p Profile
	if err := tx.QueryRowContext(ctx, `SELECT id,name,data_json,is_default,created_ns,updated_ns FROM profiles WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.DataJSON, &p.IsDefault, &p.CreatedNS, &p.UpdatedNS); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, ErrNotFound
		}
		return Profile{}, err
	}
	if name != nil {
		p.Name = *name
	}
	if dataJSON != nil {
		p.DataJSON = *dataJSON
	}
	now := nowNS()
	if isDefault != nil {
		if !*isDefault && p.IsDefault {
			return Profile{}, ErrProfileDefault
		}
		if *isDefault {
			if _, err := tx.ExecContext(ctx, `UPDATE profiles SET is_default=0 WHERE is_default=1 AND id<>?`, id); err != nil {
				return Profile{}, err
			}
			p.IsDefault = true
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE profiles SET name=?,data_json=?,is_default=?,updated_ns=? WHERE id=?`, p.Name, p.DataJSON, boolInt(p.IsDefault), now, id); err != nil {
		return Profile{}, err
	}
	p.UpdatedNS = now
	if err := tx.Commit(); err != nil {
		return Profile{}, err
	}
	return p, nil
}

func (s *Store) DeleteProfile(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var isDefault bool
	if err := tx.QueryRowContext(ctx, `SELECT is_default FROM profiles WHERE id=?`, id).Scan(&isDefault); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM profiles`).Scan(&count); err != nil {
		return err
	}
	if count <= 1 {
		return ErrProfileLast
	}
	if isDefault {
		return ErrProfileDefault
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM profiles WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ProfileAssets(ctx context.Context, profileID int64) ([]ProfileAsset, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,profile_id,kind,path,sha256,bytes,uploaded_ns FROM profile_assets WHERE profile_id=? ORDER BY kind`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProfileAsset
	for rows.Next() {
		var a ProfileAsset
		if err := rows.Scan(&a.ID, &a.ProfileID, &a.Kind, &a.Path, &a.SHA256, &a.Bytes, &a.UploadedNS); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) GetProfileAsset(ctx context.Context, profileID int64, kind string) (ProfileAsset, error) {
	var a ProfileAsset
	err := s.db.QueryRowContext(ctx, `SELECT id,profile_id,kind,path,sha256,bytes,uploaded_ns FROM profile_assets WHERE profile_id=? AND kind=?`, profileID, kind).
		Scan(&a.ID, &a.ProfileID, &a.Kind, &a.Path, &a.SHA256, &a.Bytes, &a.UploadedNS)
	if errors.Is(err, sql.ErrNoRows) {
		return ProfileAsset{}, ErrNotFound
	}
	return a, err
}

func (s *Store) UpsertProfileAsset(ctx context.Context, a ProfileAsset) error {
	if a.UploadedNS == 0 {
		a.UploadedNS = nowNS()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO profile_assets(profile_id,kind,path,sha256,bytes,uploaded_ns) VALUES(?,?,?,?,?,?)
		ON CONFLICT(profile_id,kind) DO UPDATE SET path=excluded.path, sha256=excluded.sha256, bytes=excluded.bytes, uploaded_ns=excluded.uploaded_ns`,
		a.ProfileID, a.Kind, a.Path, a.SHA256, a.Bytes, a.UploadedNS)
	return err
}

func (s *Store) DeleteProfileAsset(ctx context.Context, profileID int64, kind string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM profile_assets WHERE profile_id=? AND kind=?`, profileID, kind)
	return err
}

// MissingCoverDirs aggregates tracks whose effective cover state is missing by
// (root, directory). It reads only DB facts.
func (s *Store) MissingCoverDirs(ctx context.Context, limit int) ([]CoverDirCount, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := s.db.QueryContext(ctx, `SELECT root_id,rel_path FROM tracks WHERE cover_state='missing'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type key struct {
		root int64
		dir  string
	}
	counts := map[key]int64{}
	for rows.Next() {
		var root int64
		var rel string
		if err := rows.Scan(&root, &rel); err != nil {
			return nil, err
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		if dir == "." {
			dir = ""
		}
		counts[key{root, dir}]++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]CoverDirCount, 0, len(counts))
	for k, n := range counts {
		out = append(out, CoverDirCount{RootID: k.root, Dir: k.dir, Count: n})
	}
	// deterministic: highest count, then root, then dir
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Count > out[i].Count ||
				(out[j].Count == out[i].Count && (out[j].RootID < out[i].RootID || (out[j].RootID == out[i].RootID && out[j].Dir < out[i].Dir))) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ReviewTracks returns the first N needs_review tracks in a stable rel_path
// order for the home "review" component.
func (s *Store) ReviewTracks(ctx context.Context, limit int) ([]TrackItem, error) {
	if limit <= 0 {
		limit = 5
	}
	items, _, err := s.ListTracks(ctx, TrackFilter{Filter: "needs_review", Sort: "rel_path", Order: "asc", Page: 1, PageSize: limit})
	return items, err
}

// VerificationSince counts decision verification states at or after sinceNS.
func (s *Store) VerificationSince(ctx context.Context, sinceNS int64) (VerificationStats, error) {
	var v VerificationStats
	err := s.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN verify_state='verified' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verify_state='rolled_back' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN verify_state='restore_failed' THEN 1 ELSE 0 END),0)
		FROM decisions WHERE applied_ns>=?`, sinceNS).Scan(&v.Verified, &v.RolledBack, &v.RestoreFailed)
	return v, err
}

// WritesSince counts write outcomes at or after sinceNS.
func (s *Store) WritesSince(ctx context.Context, sinceNS int64) (WriteCounts, error) {
	var w WriteCounts
	err := s.fillWrites(ctx, sinceNS, &w)
	return w, err
}
