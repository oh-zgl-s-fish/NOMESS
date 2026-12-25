package catalog

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "lyra.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestSchemaWALAndTables(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	var mode string
	if err := s.DB().QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode=%q err=%v", mode, err)
	}
	var check string
	if err := s.DB().QueryRowContext(ctx, "PRAGMA quick_check").Scan(&check); err != nil || check != "ok" {
		t.Fatalf("quick_check=%q err=%v", check, err)
	}
	tables := []string{"tracks", "albums", "track_tags", "jobs", "candidates", "decisions", "write_intents", "provider_health", "runs", "notice_ack", "stats_daily"}
	for _, tbl := range tables {
		var n int
		if err := s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", tbl).Scan(&n); err != nil || n != 1 {
			t.Errorf("table %s missing (err=%v)", tbl, err)
		}
	}
}

func TestScannedTrackStateAndStats(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	ids, err := s.SyncRoots(ctx, []string{"/tmp/library"})
	if err != nil {
		t.Fatal(err)
	}
	track := ScannedTrack{RootID: ids["/tmp/library"], RelPath: "A/Album/01.flac", Inode: 1, Size: 100, MtimeNS: 1, Format: "flac",
		DurationMS: 1000, FileSig: "sig1", AlbumKey: "1|a|album", Album: "Album", AlbumArtist: "A", AlbumDir: "A/Album",
		CoverState: "embedded", LyricsState: "embedded", CoverEmbedded: true, LyricsEmbedded: true,
		Tags: []Tag{{Field: "title", Value: "Title", Source: "embedded"}, {Field: "artist", Value: "A", Source: "embedded"},
			{Field: "artist", Value: "B", Source: "embedded"}, {Field: "genre", Value: "Rock", Source: "embedded"}}}
	id, err := s.SaveScannedTrack(ctx, track)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RecalcAlbums(ctx); err != nil {
		t.Fatal(err)
	}
	tr, err := s.GetTrack(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tr.FileSig != "sig1" || tr.AlbumID == 0 || !tr.CoverEmbedded || !tr.LyricsEmbedded {
		t.Fatalf("track not persisted correctly: %+v", tr)
	}
	// Simulate a successful write's provenance; a rescan with the same sig must
	// keep the source, while a changed file replaces tags and resets state.
	if err := s.ReplaceTagsForField(ctx, id, "title", "provider-x", []string{"Written"}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateTrackState(ctx, id, "matched_auto", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveScannedTrack(ctx, track); err != nil {
		t.Fatal(err)
	}
	tr, _ = s.GetTrack(ctx, id)
	if tr.State != "matched_auto" {
		t.Fatalf("same-sig rescan reset state to %q", tr.State)
	}
	tags, _ := s.Tags(ctx, id)
	found := false
	for _, tag := range tags {
		if tag.Field == "title" && tag.Value == "Written" && tag.Source == "provider-x" {
			found = true
		}
	}
	if !found {
		t.Fatalf("same-sig rescan lost provider provenance: %+v", tags)
	}
	changed := track
	changed.FileSig = "sig2"
	changed.Tags = []Tag{{Field: "title", Value: "Fresh", Source: "embedded"}}
	if _, err := s.SaveScannedTrack(ctx, changed); err != nil {
		t.Fatal(err)
	}
	tr, _ = s.GetTrack(ctx, id)
	if tr.State != "new" {
		t.Fatalf("changed file state=%q, want new", tr.State)
	}

	// Stats must equal direct SQL counts.
	stats, err := s.Stats(ctx, StatsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var n, albums int64
	_ = s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM tracks").Scan(&n)
	_ = s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM albums").Scan(&albums)
	if stats.TrackCount != n || stats.AlbumCount != albums || !stats.Scanned {
		t.Fatalf("stats mismatch tracks=%d/%d albums=%d/%d", stats.TrackCount, n, stats.AlbumCount, albums)
	}
	if stats.TagCoverage["title"].Have != 1 || stats.TagCoverage["genre"].Have != 0 {
		t.Fatalf("coverage=%+v", stats.TagCoverage)
	}
	if stats.Cover.TracksHave != 1 || stats.Lyrics.Have != 1 {
		t.Fatalf("cover/lyrics coverage wrong: %+v %+v", stats.Cover, stats.Lyrics)
	}
	if stats.HasTrends || len(stats.StatsDaily) != 0 {
		// TrendSVG is added by httpapi; catalog must not fabricate daily data.
		t.Fatalf("fake trends: %+v", stats.StatsDaily)
	}
}

func TestEmptyStatsUsesRealZeroes(t *testing.T) {
	s := openTest(t)
	st, err := s.Stats(context.Background(), StatsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if st.Scanned || st.TrackCount != 0 || st.AlbumCount != 0 {
		t.Fatalf("empty stats=%+v", st)
	}
	for _, f := range []string{"title", "artist", "album", "year", "genre"} {
		if _, ok := st.TagCoverage[f]; !ok {
			t.Errorf("coverage key %s missing", f)
		}
	}
	if st.States["needs_review"] != 0 || st.States["no_match"] != 0 || st.States["error"] != 0 {
		t.Fatalf("states must be present zeroes: %+v", st.States)
	}
	if st.Jobs["queued"] != 0 {
		t.Fatalf("jobs zero missing")
	}
	if st.HasTrends || len(st.StatsDaily) != 0 {
		t.Fatal("no history must not fabricate trend rows")
	}
}

func TestNoticeIsSingleAndIdempotent(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if _, _, _, _, ok, _ := s.NoticeAck(ctx); ok {
		t.Fatal("fresh DB has notice ack")
	}
	if err := s.AcceptNotice(ctx, "v1", "web", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	_, first, _, _, ok, _ := s.NoticeAck(ctx)
	if !ok {
		t.Fatal("ack not stored")
	}
	if err := s.AcceptNotice(ctx, "v2", "cli", "local"); err != nil {
		t.Fatal(err)
	}
	ver, second, via, _, _, _ := s.NoticeAck(ctx)
	if ver != "v1" || second != first || via != "web" {
		t.Fatalf("repeated accept rewrote the one record: ver=%s first=%d second=%d via=%s", ver, first, second, via)
	}
	var count int
	_ = s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM notice_ack").Scan(&count)
	if count != 1 {
		t.Fatalf("notice_ack rows=%d", count)
	}
}

func TestJobsClaimAndDecisions(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	j, err := s.EnqueueJob(ctx, "scan", `{}`, 0, "test")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.ClaimNextJob(ctx)
	if err != nil || got.ID != j.ID || got.State != "running" {
		t.Fatalf("claim=%+v err=%v", got, err)
	}
	if _, err := s.ClaimNextJob(ctx); err != ErrNotFound {
		t.Fatalf("second claim err=%v", err)
	}
	if err := s.FinishJob(ctx, j.ID, "done", ""); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationFromV1AddsOldSourceWithoutLosingDecisions(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, migrations[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA user_version=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO decisions(action,field,old_value,new_value,provider,applied_ns,verify_state,backup_ref,undo_state,run_id) VALUES('tag','title','Old','New','p',1,'verified','ref','',0)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open/migrate v1: %v", err)
	}
	defer s.Close()
	var version int
	if err := s.DB().QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("user_version=%d err=%v, want %d", version, err, schemaVersion)
	}
	var n int
	if err := s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('decisions') WHERE name='old_source'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("old_source column missing after migration: n=%d err=%v", n, err)
	}
	var val, src string
	if err := s.DB().QueryRowContext(ctx, "SELECT new_value,old_source FROM decisions WHERE field='title'").Scan(&val, &src); err != nil {
		t.Fatal(err)
	}
	if val != "New" || src != "" {
		t.Fatalf("existing decision lost/changed: new=%q old_source=%q", val, src)
	}
}

func TestLyricsStatsCountTracksOnce(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	ids, err := s.SyncRoots(ctx, []string{"/tmp/library"})
	if err != nil {
		t.Fatal(err)
	}
	tracks := []ScannedTrack{
		{RootID: ids["/tmp/library"], RelPath: "A/Album/01.flac", Inode: 1, Size: 100, MtimeNS: 1, Format: "flac",
			DurationMS: 1000, FileSig: "sig1", AlbumKey: "1|a|album", Album: "Album", AlbumArtist: "A", AlbumDir: "A/Album",
			CoverState: "embedded", LyricsState: "plain_only", CoverEmbedded: true, LyricsEmbedded: true, LyricsPlain: true,
			Tags: []Tag{{Field: "title", Value: "One", Source: "embedded"}}},
		{RootID: ids["/tmp/library"], RelPath: "A/Album/02.flac", Inode: 2, Size: 100, MtimeNS: 1, Format: "flac",
			DurationMS: 1000, FileSig: "sig2", AlbumKey: "1|a|album", Album: "Album", AlbumArtist: "A", AlbumDir: "A/Album",
			CoverState: "embedded", LyricsState: "external", CoverEmbedded: true, LyricsEmbedded: true, LyricsExternal: true,
			Tags: []Tag{{Field: "title", Value: "Two", Source: "embedded"}}},
	}
	for _, tr := range tracks {
		if _, err := s.SaveScannedTrack(ctx, tr); err != nil {
			t.Fatal(err)
		}
	}
	st, err := s.Stats(ctx, StatsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if st.Lyrics.Total != 2 || st.Lyrics.Have != 2 || st.Lyrics.Percent != 100 {
		t.Fatalf("lyrics stats=%+v", st.Lyrics)
	}
	if st.Lyrics.Embedded != 2 || st.Lyrics.External != 1 || st.Lyrics.PlainOnly != 1 {
		t.Fatalf("lyrics breakdown=%+v", st.Lyrics)
	}
}
