package writer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dhowden/tag"

	"lyra/internal/audio"
	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/scanner"
	"lyra/internal/testutil"
)

type fixture struct {
	cfg   config.Config
	store *catalog.Store
	root  string
	id    int64
	path  string
	track catalog.Track
}

func newFixture(t *testing.T, ext string, comments map[string][]string) fixture {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "Artist", "Album", "01."+ext)
	var err error
	if ext == "flac" {
		err = testutil.WriteFLACBytes(path, testutil.Options{Comments: comments, DurationMS: 10000})
	} else {
		err = testutil.WriteMP3(path, testutil.Options{Comments: comments})
	}
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Server.DataDir = t.TempDir()
	cfg.Write.RetainBackups = true
	st, err := catalog.Open(filepath.Join(cfg.Server.DataDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	sc := &scanner.Scanner{Roots: []string{root}}
	if _, err := sc.Scan(context.Background(), st, false); err != nil {
		t.Fatal(err)
	}
	items, total, err := st.ListTracks(context.Background(), catalog.TrackFilter{Page: 1, PageSize: 10})
	if err != nil || total != 1 {
		t.Fatalf("scan total=%d err=%v", total, err)
	}
	tr, err := st.GetTrack(context.Background(), items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	return fixture{cfg: cfg, store: st, root: root, id: tr.ID, path: path, track: tr}
}

func (f fixture) writer() *Writer { return &Writer{Store: f.store, Config: f.cfg.Write} }

func fileSHA(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestFLACFillVerifiesAndUndoRestoresBytes(t *testing.T) {
	f := newFixture(t, "flac", map[string][]string{"TITLE": {"Old"}})
	origSHA := fileSHA(t, f.path)
	origAudio, err := audio.AudioHash(f.path)
	if err != nil {
		t.Fatal(err)
	}
	res, err := f.writer().Apply(context.Background(), Request{
		TrackID: f.id, Mode: "fill", Fields: map[string][]string{
			"title": {"New"}, "artists": {"Artist A", "Artist B"}, "album": {"Album X"}, "genre": {"Rock"},
		}, Provider: "test-provider",
	})
	if err != nil {
		t.Fatalf("apply: %v (res=%+v)", err, res)
	}
	if res.VerifyState != "verified" || len(res.DecisionIDs) != 3 {
		t.Fatalf("res=%+v", res)
	}
	if got, _ := audio.AudioHash(f.path); got != origAudio {
		t.Fatalf("audio region hash changed: %s vs %s", origAudio, got)
	}
	// Title was non-empty: fill must leave it alone. The other three are written.
	// The independent reader checks repeated ARTIST values without dhowden's
	// NUL-joining limitation.
	snap, err := readSnapshot(f.path)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Title != "Old" {
		t.Fatalf("fill overwrote existing title: %q", snap.Title)
	}
	if snap.Genre != "Rock" {
		t.Fatalf("genre not written: %q", snap.Genre)
	}
	if len(snap.Artists) != 2 || snap.Artists[0] != "Artist A" || snap.Artists[1] != "Artist B" {
		t.Fatalf("multi artist not written: %#v", snap.Artists)
	}
	// One decision must be a tag decision; undo it and compare original bytes.
	d, err := f.store.GetDecision(context.Background(), res.DecisionIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	if d.VerifyState != "verified" || d.BackupRef == "" {
		t.Fatalf("decision not verified/backed: %+v", d)
	}
	u, err := f.writer().Undo(context.Background(), UndoRequest{TrackID: f.id, DecisionID: d.ID})
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if !u.ByteExact || u.VerifyState != "restored" {
		t.Fatalf("undo result=%+v", u)
	}
	if got := fileSHA(t, f.path); got != origSHA {
		t.Fatalf("undo did not restore exact bytes: %s vs %s", got, origSHA)
	}
	// The DB track_tags (the API's source of truth) must follow the restored
	// file: title back to Old, and fields that were absent before the write
	// removed again. artist was multi-valued and must be removed completely.
	tags, _ := f.store.Tags(context.Background(), f.id)
	got := map[string][]string{}
	for _, tag := range tags {
		got[tag.Field] = append(got[tag.Field], tag.Value)
	}
	if len(got["title"]) != 1 || got["title"][0] != "Old" {
		t.Fatalf("track_tags title not restored: %+v", got)
	}
	for _, field := range []string{"artist", "album", "genre"} {
		if len(got[field]) != 0 {
			t.Fatalf("track_tags %s should have been removed on undo: %+v", field, got)
		}
	}
	if len(tags) != 1 || tags[0].Source != "embedded" {
		t.Fatalf("track_tags source/rows unexpected after undo: %+v", tags)
	}
}

func TestFinalVerifyFailureRollsBackOriginal(t *testing.T) {
	f := newFixture(t, "flac", map[string][]string{"TITLE": {"Keep"}})
	origSHA := fileSHA(t, f.path)
	w := f.writer()
	w.InjectVerifyFailure = func(stage, kind, target string) error {
		if stage == "final" {
			return errors.New("injected final verification failure")
		}
		return nil
	}
	res, err := w.Apply(context.Background(), Request{
		TrackID: f.id, Mode: "fill", Fields: map[string][]string{"album": {"Broken"}}, Provider: "x",
	})
	if err == nil {
		t.Fatal("expected verify failure")
	}
	if res.VerifyState != "rolled_back" {
		t.Fatalf("verify state=%q err=%v", res.VerifyState, err)
	}
	if got := fileSHA(t, f.path); got != origSHA {
		t.Fatalf("rollback failed: file hash %s != original %s", got, origSHA)
	}
	decisions, _ := f.store.DecisionsForTrack(context.Background(), f.id)
	found := false
	for _, d := range decisions {
		if d.VerifyState == "rolled_back" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no rolled_back decision recorded: %+v", decisions)
	}
	// No temp file may remain.
	ents, _ := os.ReadDir(filepath.Dir(f.path))
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".lyra-tmp-") {
			t.Fatalf("temp left behind: %s", e.Name())
		}
	}
}

func TestBackupFailureWritesNothing(t *testing.T) {
	f := newFixture(t, "flac", map[string][]string{"TITLE": {"Keep"}})
	origSHA := fileSHA(t, f.path)
	w := f.writer()
	w.InjectBackupFailure = func(kind, target string) error { return errors.New("injected backup failure") }
	_, err := w.Apply(context.Background(), Request{TrackID: f.id, Mode: "fill", Fields: map[string][]string{"album": {"No"}}})
	if err == nil || !strings.Contains(err.Error(), "backup") {
		t.Fatalf("expected backup failure, got %v", err)
	}
	if got := fileSHA(t, f.path); got != origSHA {
		t.Fatalf("file changed despite backup failure")
	}
	decisions, _ := f.store.DecisionsForTrack(context.Background(), f.id)
	if len(decisions) != 0 {
		t.Fatalf("decisions recorded for a write that never happened: %+v", decisions)
	}
}

func TestStaleFileSigRefused(t *testing.T) {
	f := newFixture(t, "flac", nil)
	if _, err := f.writer().Apply(context.Background(), Request{
		TrackID: f.id, ExpectedFileSig: "not-the-current-sig", Mode: "fill", Fields: map[string][]string{"title": {"X"}},
	}); err == nil {
		t.Fatal("stale file_sig was accepted")
	}
}

func TestExistingLyricsAndCoverAreFilledOnlyWhenMissing(t *testing.T) {
	f := newFixture(t, "flac", nil)
	w := f.writer()
	res, err := w.Apply(context.Background(), Request{
		TrackID: f.id, Mode: "fill",
		Cover:  &CoverInput{Data: testutil.PNGBytes()},
		Lyrics: &LyricsInput{Text: "[00:01.00]line\n"},
	})
	if err != nil {
		t.Fatalf("apply sidecars: %v", err)
	}
	if res.VerifyState != "verified" {
		t.Fatalf("res=%+v", res)
	}
	dir := filepath.Dir(f.path)
	if _, err := os.Stat(filepath.Join(dir, "cover.png")); err != nil {
		t.Fatalf("cover.png missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "01.lrc")); err != nil {
		t.Fatalf("01.lrc missing: %v", err)
	}
	// A second fill with different bytes must be a no-op.
	beforeCover := shaFile(t, filepath.Join(dir, "cover.png"))
	res2, err := w.Apply(context.Background(), Request{
		TrackID: f.id, Mode: "fill",
		Cover:  &CoverInput{Data: testutil.PNGBytes()},
		Lyrics: &LyricsInput{Text: "[00:02.00]other\n"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.DecisionIDs) != 0 {
		t.Fatalf("second fill changed existing sidecars: %+v", res2)
	}
	if shaFile(t, filepath.Join(dir, "cover.png")) != beforeCover {
		t.Fatal("cover overwritten by fill")
	}
	// Undo the lyrics decision: since it was newly created, undo removes it.
	for _, id := range res.DecisionIDs {
		d, _ := f.store.GetDecision(context.Background(), id)
		if d.Action == "lyrics" {
			if _, err := w.Undo(context.Background(), UndoRequest{TrackID: f.id, DecisionID: id}); err != nil {
				t.Fatalf("undo lyrics: %v", err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "01.lrc")); err == nil {
		t.Fatal("undo did not remove newly-created lyrics sidecar")
	}
}

func TestMP3WritesAndAudioHashUnchanged(t *testing.T) {
	f := newFixture(t, "mp3", nil)
	before, err := audio.AudioHash(f.path)
	if err != nil {
		t.Skipf("synthetic mp3 audio hash: %v", err)
	}
	res, err := f.writer().Apply(context.Background(), Request{
		TrackID: f.id, Mode: "fill", Fields: map[string][]string{
			"title": {"MP3 Title"}, "artists": {"A", "B"}, "album": {"MP3 Album"}, "year": {"2004"},
		}, Provider: "mp3-test",
	})
	if err != nil {
		t.Fatalf("mp3 apply: %v res=%+v", err, res)
	}
	if got, _ := audio.AudioHash(f.path); got != before {
		t.Fatalf("mp3 audio region changed")
	}
	fd, _ := os.Open(f.path)
	m, err := tag.ReadFrom(fd)
	fd.Close()
	if err != nil {
		t.Fatal(err)
	}
	if m.Title() != "MP3 Title" || m.Album() != "MP3 Album" || m.Year() != 2004 {
		t.Fatalf("mp3 tags not written: title=%q album=%q year=%d", m.Title(), m.Album(), m.Year())
	}
	if !strings.Contains(m.Artist(), "A") || !strings.Contains(m.Artist(), "B") {
		t.Fatalf("mp3 multi artist=%q", m.Artist())
	}
}

func shaFile(t *testing.T, p string) string {
	t.Helper()
	return fileSHA(t, p)
}

func TestRecoverIntentRestoresUnverifiedReplacement(t *testing.T) {
	f := newFixture(t, "flac", map[string][]string{"TITLE": {"Original"}})
	oldSHA := fileSHA(t, f.path)
	backup := filepath.Join(filepath.Dir(f.path), ".lyra-bak-tag-test")
	if err := copyFileSync(f.path, backup, 0o644); err != nil {
		t.Fatal(err)
	}
	// Simulate a crash after replace, before verification: append bytes so the
	// target is no longer the original.
	raw, _ := os.ReadFile(f.path)
	if err := os.WriteFile(f.path, append(raw, 0xde, 0xad, 0xbe, 0xef), 0o644); err != nil {
		t.Fatal(err)
	}
	newSHA := fileSHA(t, f.path)
	id, err := f.store.InsertIntent(context.Background(), catalog.Intent{
		TrackID: f.id, TargetPath: f.path, Kind: "tag", BackupPath: backup,
		OldSHA256: oldSHA, NewSHA256: newSHA, State: "written",
	})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := f.writer().RecoverIntents(context.Background())
	if err != nil || len(rec) != 1 || rec[0].State != "rolled_back" {
		t.Fatalf("recover=%+v err=%v", rec, err)
	}
	if got := fileSHA(t, f.path); got != oldSHA {
		t.Fatalf("intent recovery did not restore original: %s vs %s", got, oldSHA)
	}
	var state string
	_ = f.store.DB().QueryRowContext(context.Background(), "SELECT state FROM write_intents WHERE id=?", id).Scan(&state)
	if state != "rolled_back" {
		t.Fatalf("intent state=%s", state)
	}
	tr, _ := f.store.GetTrack(context.Background(), f.id)
	if tr.State != "error" {
		t.Fatalf("track state after recovery=%s", tr.State)
	}
}

func TestRecoverIntentRemovesNewSidecarAndPreservesExternalConflict(t *testing.T) {
	f := newFixture(t, "flac", nil)
	dir := filepath.Dir(f.path)
	cover := filepath.Join(dir, "cover.png")
	if err := os.WriteFile(cover, testutil.PNGBytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	coverSHA := fileSHA(t, cover)
	if _, err := f.store.InsertIntent(context.Background(), catalog.Intent{
		TrackID: f.id, TargetPath: cover, Kind: "cover", OriginalAbsent: true,
		NewSHA256: coverSHA, State: "written",
	}); err != nil {
		t.Fatal(err)
	}
	rec, err := f.writer().RecoverIntents(context.Background())
	if err != nil || len(rec) != 1 || rec[0].State != "rolled_back" {
		t.Fatalf("sidecar recover=%+v err=%v", rec, err)
	}
	if _, err := os.Stat(cover); !os.IsNotExist(err) {
		t.Fatalf("new sidecar was not removed on recovery: %v", err)
	}
	// External conflict: neither the old bytes nor our known new bytes; the
	// recovery must not overwrite the target.
	oldSHA := fileSHA(t, f.path)
	if err := os.WriteFile(f.path, []byte("someone else changed this"), 0o644); err != nil {
		t.Fatal(err)
	}
	foreign := fileSHA(t, f.path)
	if _, err := f.store.InsertIntent(context.Background(), catalog.Intent{
		TrackID: f.id, TargetPath: f.path, Kind: "tag", OldSHA256: oldSHA,
		NewSHA256: "0000000000000000000000000000000000000000000000000000000000000000", State: "written",
	}); err != nil {
		t.Fatal(err)
	}
	rec, err = f.writer().RecoverIntents(context.Background())
	if err != nil || len(rec) != 1 || rec[0].State != KindExternalConflict {
		t.Fatalf("external conflict recover=%+v err=%v", rec, err)
	}
	if got := fileSHA(t, f.path); got != foreign {
		t.Fatal("recovery overwrote an externally changed target")
	}
}

func TestUndoWithoutRetainedBackupRestoresTagValueOnly(t *testing.T) {
	f := newFixture(t, "flac", nil)
	res, err := f.writer().Apply(context.Background(), Request{
		TrackID: f.id, Mode: "fill", Fields: map[string][]string{"title": {"Temporary"}}, Provider: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	d, _ := f.store.GetDecision(context.Background(), res.DecisionIDs[0])
	var man backupManifest
	if err := json.Unmarshal([]byte(d.BackupRef), &man); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(man.Backup); err != nil {
		t.Fatal(err)
	}
	u, err := f.writer().Undo(context.Background(), UndoRequest{TrackID: f.id, DecisionID: d.ID})
	if err != nil {
		t.Fatalf("fallback undo: %v", err)
	}
	if u.ByteExact {
		t.Fatal("fallback undo must not claim byte-exact restore")
	}
	snap, _ := readSnapshot(f.path)
	if snap.Title != "" {
		t.Fatalf("fallback undo left title %q", snap.Title)
	}
}

func TestPruneBackupsHonorsRetention(t *testing.T) {
	f := newFixture(t, "flac", nil)
	res, err := f.writer().Apply(context.Background(), Request{TrackID: f.id, Mode: "fill", Fields: map[string][]string{"title": {"T"}}})
	if err != nil {
		t.Fatal(err)
	}
	d, _ := f.store.GetDecision(context.Background(), res.DecisionIDs[0])
	var man backupManifest
	if err := json.Unmarshal([]byte(d.BackupRef), &man); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(man.Backup); err != nil {
		t.Fatalf("backup missing before prune: %v", err)
	}
	w := &Writer{Store: f.store, Config: f.cfg.Write}
	w.Config.BackupKeepDays = 0
	removed, err := w.PruneBackups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("expired backup was not pruned")
	}
	if _, err := os.Stat(man.Backup); !os.IsNotExist(err) {
		t.Fatalf("pruned backup still exists: %v", err)
	}
}

func TestRecoveryFinalizesCommittedVerifiedLedger(t *testing.T) {
	f := newFixture(t, "flac", nil)
	res, err := f.writer().Apply(context.Background(), Request{TrackID: f.id, Mode: "fill", Fields: map[string][]string{"title": {"Committed"}}})
	if err != nil {
		t.Fatal(err)
	}
	after := fileSHA(t, f.path)
	var intentID int64
	if err := f.store.DB().QueryRowContext(context.Background(), "SELECT id FROM write_intents WHERE track_id=? ORDER BY id DESC LIMIT 1", f.id).Scan(&intentID); err != nil {
		t.Fatal(err)
	}
	// Simulate a crash window after the verified decision batch and before the
	// intent was marked verified. Recovery must not roll back a fully verified
	// write that already has a committed ledger.
	if _, err := f.store.DB().ExecContext(context.Background(), "UPDATE write_intents SET state='written' WHERE id=?", intentID); err != nil {
		t.Fatal(err)
	}
	rec, err := f.writer().RecoverIntents(context.Background())
	if err != nil || len(rec) != 1 || rec[0].State != "verified" {
		t.Fatalf("recover=%+v err=%v", rec, err)
	}
	if got := fileSHA(t, f.path); got != after {
		t.Fatal("recovery rolled back a committed verified write")
	}
	var state string
	_ = f.store.DB().QueryRowContext(context.Background(), "SELECT state FROM write_intents WHERE id=?", intentID).Scan(&state)
	if state != "verified" {
		t.Fatalf("intent state=%s", state)
	}
	_ = res
}

func TestUndoRestoresEditedFieldAndItsOriginalSource(t *testing.T) {
	f := newFixture(t, "flac", map[string][]string{"TITLE": {"Old"}})
	res, err := f.writer().Apply(context.Background(), Request{
		TrackID: f.id, Mode: "force", Fields: map[string][]string{"title": {"Edited"}}, Provider: "manual",
	})
	if err != nil {
		t.Fatal(err)
	}
	tags, _ := f.store.Tags(context.Background(), f.id)
	if len(tags) != 1 || tags[0].Value != "Edited" {
		t.Fatalf("pre-undo tags=%+v", tags)
	}
	if _, err := f.writer().Undo(context.Background(), UndoRequest{TrackID: f.id, DecisionID: res.DecisionIDs[0]}); err != nil {
		t.Fatal(err)
	}
	tags, _ = f.store.Tags(context.Background(), f.id)
	if len(tags) != 1 || tags[0].Field != "title" || tags[0].Value != "Old" || tags[0].Source != "embedded" {
		t.Fatalf("undo did not restore tag value/source: %+v", tags)
	}
}

func TestEmbeddedCoverAndLyricsDoNotWriteSidecars(t *testing.T) {
	for _, ext := range []string{"flac", "mp3"} {
		t.Run(ext, func(t *testing.T) {
			f := newFixture(t, ext, map[string][]string{"TITLE": {"Song"}})
			res, err := f.writer().Apply(context.Background(), Request{
				TrackID: f.id, Mode: "force", CoverTarget: "embedded", LyricsTarget: "embedded",
				Cover:  &CoverInput{Data: testutil.PNGBytes()},
				Lyrics: &LyricsInput{Text: "[00:01.00]line\n"},
			})
			if err != nil {
				t.Fatalf("embedded apply: %v (res=%+v)", err, res)
			}
			if res.VerifyState != "verified" {
				t.Fatalf("embedded verify=%+v", res)
			}
			snap, err := readSnapshot(f.path)
			if err != nil {
				t.Fatal(err)
			}
			if !snap.EmbeddedCover || snap.CoverHash != sha256Hex(testutil.PNGBytes()) {
				t.Fatalf("embedded cover missing/not exact: %+v", snap)
			}
			if strings.TrimSpace(snap.Lyrics) != "[00:01.00]line" {
				t.Fatalf("embedded lyrics=%q", snap.Lyrics)
			}
			dir := filepath.Dir(f.path)
			if _, err := os.Stat(filepath.Join(dir, "cover.png")); !os.IsNotExist(err) {
				t.Fatalf("unexpected sidecar cover: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "01.lrc")); !os.IsNotExist(err) {
				t.Fatalf("unexpected sidecar lyrics: %v", err)
			}
			tr, err := f.store.GetTrack(context.Background(), f.id)
			if err != nil {
				t.Fatal(err)
			}
			if !tr.CoverEmbedded || !tr.LyricsEmbedded {
				t.Fatalf("DB embedded facts not refreshed: cover=%v lyrics=%v", tr.CoverEmbedded, tr.LyricsEmbedded)
			}
		})
	}
}

func TestEmbeddedLyricsWorksWithSidecarDisabled(t *testing.T) {
	f := newFixture(t, "flac", map[string][]string{"TITLE": {"Song"}})
	f.cfg.Write.LyricsSidecar = false
	res, err := f.writer().Apply(context.Background(), Request{
		TrackID: f.id, Mode: "force", LyricsTarget: "embedded",
		Lyrics: &LyricsInput{Text: "[00:01.00]line\n"},
	})
	if err != nil {
		t.Fatalf("embedded lyrics with sidecar disabled: %v (res=%+v)", err, res)
	}
	if res.VerifyState != "verified" {
		t.Fatalf("verify=%+v", res)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(f.path), "01.lrc")); !os.IsNotExist(err) {
		t.Fatalf("unexpected sidecar lyrics: %v", err)
	}
}
