package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"lyra/internal/catalog"
	"lyra/internal/testutil"
)

func scanFixture(t *testing.T, follow bool) (*catalog.Store, string, Result) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "Artist", "Album")
	track := filepath.Join(dir, "01.flac")
	comments := map[string][]string{
		"TITLE": {"Song"}, "ARTIST": {"Artist"}, "ALBUM": {"Album"}, "ALBUMARTIST": {"Artist"},
		"DATE": {"2004"}, "TRACKNUMBER": {"1"}, "DISCNUMBER": {"1"}, "GENRE": {"Rock"},
	}
	if err := testutil.WriteFLACBytes(track, testutil.Options{Comments: comments, Picture: true, Lyrics: "[00:00.00]line", DurationMS: 10000}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cover.jpg"), testutil.PNGBytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "01.lrc"), []byte("[00:00.00]line"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := catalog.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	sc := &Scanner{Roots: []string{root}, FollowSymlinks: follow}
	res, err := sc.Scan(context.Background(), st, false)
	if err != nil {
		t.Fatal(err)
	}
	return st, root, res
}

func TestScanTagsDurationCoverLyricsAndSidecars(t *testing.T) {
	st, root, res := scanFixture(t, false)
	if res.Errors != 0 || res.Scanned != 1 {
		t.Fatalf("scan result=%+v", res)
	}
	items, total, err := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 100})
	if err != nil || total != 1 {
		t.Fatalf("list total=%d err=%v", total, err)
	}
	it := items[0]
	if it.Title != "Song" || len(it.Artists) != 1 || it.Artists[0] != "Artist" || it.Album != "Album" || it.DurationMS != 10000 {
		t.Fatalf("list item=%+v", it)
	}
	if it.CoverState != "external" || it.LyricsState != "external" {
		t.Fatalf("effective states cover=%s lyrics=%s", it.CoverState, it.LyricsState)
	}
	tr, _ := st.GetTrack(context.Background(), it.ID)
	if !tr.CoverEmbedded || !tr.CoverExternal || !tr.LyricsEmbedded || !tr.LyricsExternal {
		t.Fatalf("embedded/external flags lost: %+v", tr)
	}
	// Removing the sidecars must reveal embedded cover/lyrics, not "missing".
	dir := filepath.Dir(filepath.Join(root, it.RelPath))
	_ = os.Remove(filepath.Join(dir, "cover.jpg"))
	_ = os.Remove(filepath.Join(dir, "01.lrc"))
	sc := &Scanner{Roots: []string{root}}
	if _, err := sc.Scan(context.Background(), st, true); err != nil {
		t.Fatal(err)
	}
	tr, _ = st.GetTrack(context.Background(), it.ID)
	if tr.CoverState != "embedded" || tr.CoverEmbedded == false {
		t.Fatalf("embedded cover not counted after sidecar removal: %+v", tr)
	}
	if tr.LyricsState != "embedded" {
		t.Fatalf("embedded lyrics not counted after sidecar removal: %s", tr.LyricsState)
	}
}

func TestFileSigChangesAndOldSigDoesNotMatch(t *testing.T) {
	st, root, _ := scanFixture(t, false)
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 100})
	it := items[0]
	old, _ := st.GetTrack(context.Background(), it.ID)
	path := filepath.Join(root, it.RelPath)
	newTime := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, newTime, newTime); err != nil {
		t.Fatal(err)
	}
	sc := &Scanner{Roots: []string{root}}
	if _, err := sc.Scan(context.Background(), st, false); err != nil {
		t.Fatal(err)
	}
	now, _ := st.GetTrack(context.Background(), it.ID)
	if now.FileSig == old.FileSig {
		t.Fatalf("file_sig did not change after mtime change: %s", now.FileSig)
	}
	if now.State != "new" {
		t.Fatalf("changed file didn't return to new: %s", now.State)
	}
}

func TestSymlinkOutsideRootIsNotFollowed(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	ext := filepath.Join(outside, "secret.flac")
	if err := testutil.WriteFLACBytes(ext, testutil.Options{Comments: map[string][]string{"TITLE": {"Secret"}}}); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ext, filepath.Join(root, "link.flac")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	st, err := catalog.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sc := &Scanner{Roots: []string{root}, FollowSymlinks: false}
	res, err := sc.Scan(context.Background(), st, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Scanned != 0 {
		t.Fatalf("followed a symlink while FollowSymlinks=false: %+v", res)
	}
	sc.FollowSymlinks = true
	res, err = sc.Scan(context.Background(), st, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Scanned != 0 || res.Errors == 0 {
		t.Fatalf("symlink escaping root was scanned or not reported: %+v", res)
	}
}

func TestRemovedFilesArePrunedFromCatalog(t *testing.T) {
	st, root, _ := scanFixture(t, false)
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if len(items) != 1 {
		t.Fatalf("tracks=%d", len(items))
	}
	if err := os.Remove(filepath.Join(root, items[0].RelPath)); err != nil {
		t.Fatal(err)
	}
	sc := &Scanner{Roots: []string{root}}
	res, err := sc.Scan(context.Background(), st, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Errors != 0 {
		t.Fatalf("scan errors=%v", res.Warnings)
	}
	_, total, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if total != 0 {
		t.Fatalf("removed file still in catalog: %d", total)
	}
	stats, _ := st.Stats(context.Background(), catalog.StatsOptions{})
	if stats.AlbumCount != 0 {
		t.Fatalf("empty album left in catalog: %d", stats.AlbumCount)
	}
}

func TestRefreshTrackReReadsEmbeddedFlags(t *testing.T) {
	st, root, _ := scanFixture(t, false)
	items, _, _ := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 100})
	it := items[0]
	path := filepath.Join(root, it.RelPath)
	if err := testutil.WriteFLACBytes(path, testutil.Options{Comments: map[string][]string{"TITLE": {"Song"}}, DurationMS: 10000}); err != nil {
		t.Fatal(err)
	}
	tr, err := st.GetTrack(context.Background(), it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := RefreshTrack(context.Background(), st, tr); err != nil {
		t.Fatal(err)
	}
	tr, err = st.GetTrack(context.Background(), it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr.CoverEmbedded || tr.LyricsEmbedded {
		t.Fatalf("refresh kept stale embedded flags: %+v", tr)
	}
}
