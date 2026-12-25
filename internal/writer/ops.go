package writer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"

	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	_ "golang.org/x/image/webp"

	"lyra/internal/audio"
	"lyra/internal/catalog"
	"lyra/internal/scanner"
)

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := ioCopy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func ioCopy(dst interface{ Write([]byte) (int, error) }, src *os.File) (int64, error) {
	buf := make([]byte, 128*1024)
	var n int64
	for {
		r, err := src.Read(buf)
		if r > 0 {
			w, werr := dst.Write(buf[:r])
			n += int64(w)
			if werr != nil {
				return n, werr
			}
		}
		if err != nil {
			if strings.Contains(err.Error(), "EOF") {
				return n, nil
			}
			return n, err
		}
	}
}

func fileInode(info os.FileInfo) int64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return int64(st.Ino)
	}
	return 0
}

func nlink(info os.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Nlink)
	}
	return 1
}

func owner(info os.FileInfo) (int, int) {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return int(st.Uid), int(st.Gid)
	}
	return os.Getuid(), os.Getgid()
}

func randomName(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "." + prefix + "-" + hex.EncodeToString(b[:])
}

func secureAudioPath(root, rel string) (string, error) {
	if root == "" {
		return "", errors.New("empty library root")
	}
	if filepath.IsAbs(rel) {
		return "", errors.New("track path must be relative")
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("track path escapes the library root")
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	abs := filepath.Join(realRoot, clean)
	parentReal, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	if !withinPath(realRoot, parentReal) {
		return "", errors.New("track directory escapes the library root")
	}
	abs = filepath.Join(parentReal, filepath.Base(abs))
	info, err := os.Lstat(abs)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("track file is a symlink")
	}
	return abs, nil
}

func withinPath(root, p string) bool {
	root = filepath.Clean(root)
	p = filepath.Clean(p)
	return p == root || strings.HasPrefix(p, root+string(filepath.Separator))
}

func (w *Writer) backup(op *fileOp) error {
	if w.InjectBackupFailure != nil {
		if err := w.InjectBackupFailure(op.kind, op.target); err != nil {
			return opErr(KindBackupFailed, err.Error())
		}
	}
	if !op.original {
		if _, err := os.Lstat(op.target); err == nil {
			return opErr(KindFileChanged, "a new sidecar appeared before write")
		} else if !errors.Is(err, os.ErrNotExist) {
			return opErr(KindBackupFailed, "stat new sidecar: "+err.Error())
		}
		op.backup = ""
		op.backupManifest = backupManifest{Kind: op.kind, Target: op.target, OriginalAbsent: true, NewSHA256: op.newSHA, TrackID: 0}
		return nil
	}
	info, err := os.Lstat(op.target)
	if err != nil {
		return opErr(KindFileChanged, "target vanished before backup")
	}
	if info.Mode().Perm()&0o222 == 0 {
		return opErr(KindReadOnly, "target is read-only")
	}
	if nlink(info) > 1 {
		return opErr(KindHardlink, "target has multiple hard links")
	}
	dir := filepath.Dir(op.target)
	bpath := filepath.Join(dir, randomName("lyra-bak-"+op.kind))
	// Prefer a hard link: no copy, same filesystem, verified by hash below.
	if err := os.Link(op.target, bpath); err != nil {
		// Fall back to a flushed copy. The backup must exist and verify before
		// any temporary/target write is allowed.
		if cerr := copyFileSync(op.target, bpath, info.Mode().Perm()); cerr != nil {
			return opErr(KindBackupFailed, "cannot create rollback backup: "+cerr.Error())
		}
	}
	bst, err := os.Stat(bpath)
	if err != nil {
		return opErr(KindBackupFailed, "backup missing after create")
	}
	if bst.Size() != info.Size() {
		os.Remove(bpath)
		return opErr(KindBackupFailed, "backup size mismatch")
	}
	hash, err := sha256File(bpath)
	if err != nil || hash != op.oldSHA {
		os.Remove(bpath)
		if err != nil {
			return opErr(KindBackupFailed, "hash backup: "+err.Error())
		}
		return opErr(KindBackupFailed, "backup hash mismatch")
	}
	op.backup = bpath
	op.backupManifest = backupManifest{
		Kind: op.kind, Target: op.target, Backup: bpath, OriginalAbsent: false,
		OldSHA256: op.oldSHA, NewSHA256: op.newSHA, Mode: uint32(op.mode.Perm()),
	}
	return nil
}

func copyFileSync(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := ioCopy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(dst)
		return err
	}
	return nil
}

func (w *Writer) makeTemp(op *fileOp) (string, error) {
	dir := filepath.Dir(op.target)
	temp := filepath.Join(dir, randomName("lyra-tmp-"+op.kind))
	mode := op.mode
	if mode == 0 {
		mode = 0o644
	}
	switch op.kind {
	case "tag":
		var err error
		format, _ := audio.FormatFromPath(op.target)
		switch format {
		case audio.FLAC:
			err = writeFLACTemp(op.target, temp, op.changes, mode, op.embed)
		case audio.MP3:
			err = writeMP3Temp(op.target, temp, op.changes, mode, op.embed)
		default:
			return "", opErr(KindUnsupported, "v1 writes only FLAC and MP3 tags")
		}
		if err != nil {
			os.Remove(temp)
			return "", opErr(KindBackupFailed, "build temp: "+err.Error())
		}
	case "cover", "lyrics":
		if err := writeAllFile(temp, op.tempData, mode); err != nil {
			os.Remove(temp)
			return "", opErr(KindBackupFailed, "write temp: "+err.Error())
		}
	default:
		return "", opErr(KindUnsupported, "unknown operation kind")
	}
	// Preserve owner when we have privilege to do so; never chmod the target.
	if op.original && (op.uid != os.Getuid() || op.gid != os.Getgid()) {
		if err := os.Chown(temp, op.uid, op.gid); err != nil {
			os.Remove(temp)
			return "", opErr(KindBackupFailed, "cannot preserve file owner")
		}
	}
	if op.kind == "tag" {
		format, _ := audio.FormatFromPath(op.target)
		ah, err := audio.AudioHashFormat(temp, format)
		if err != nil {
			os.Remove(temp)
			return "", opErr(KindBackupFailed, "hash temp audio: "+err.Error())
		}
		op.audioAfter = ah
		full, err := sha256File(temp)
		if err != nil {
			os.Remove(temp)
			return "", opErr(KindBackupFailed, "hash temp file: "+err.Error())
		}
		op.newSHA = full
	} else {
		op.audioAfter = op.newSHA
	}
	return temp, nil
}

func (w *Writer) checkStillExpected(op *fileOp) error {
	if !op.original {
		if _, err := os.Lstat(op.target); err == nil {
			return opErr(KindFileChanged, "a sidecar appeared before replacement")
		} else if !errors.Is(err, os.ErrNotExist) {
			return opErr(KindFileChanged, err.Error())
		}
		return nil
	}
	cur, err := sha256File(op.target)
	if err != nil {
		return opErr(KindFileChanged, "target vanished before replacement")
	}
	if cur != op.oldSHA {
		return opErr(KindFileChanged, "target changed before replacement")
	}
	return nil
}

func (w *Writer) verifyFile(op *fileOp, path, stage string) error {
	if w.InjectVerifyFailure != nil {
		if err := w.InjectVerifyFailure(stage, op.kind, op.target); err != nil {
			return err
		}
	}
	switch op.kind {
	case "tag":
		after, err := readSnapshot(path)
		if err != nil {
			return fmt.Errorf("read-back tags: %w", err)
		}
		want := op.before
		for field, vals := range op.changes {
			switch field {
			case "title":
				want.Title = first(vals)
			case "artists":
				want.Artists = append([]string(nil), vals...)
			case "album":
				want.Album = first(vals)
			case "album_artist":
				want.AlbumArtist = first(vals)
			case "year":
				want.Year = first(vals)
			case "genre":
				want.Genre = first(vals)
			case "track_number":
				want.TrackNumber = first(vals)
			case "disc_number":
				want.DiscNumber = first(vals)
			}
		}
		if !sameSnapshot(want, after, op.changes) {
			return fmt.Errorf("read-back tags do not match expected values")
		}
		if op.embed.cover != nil && after.CoverHash != sha256Hex(op.embed.cover) {
			return fmt.Errorf("read-back embedded cover does not match")
		}
		if op.embed.lyricsSet && strings.TrimSpace(after.Lyrics) != strings.TrimSpace(op.embed.lyrics) {
			return fmt.Errorf("read-back embedded lyrics do not match")
		}
		format, _ := audio.FormatFromPath(op.target)
		ah, err := audio.AudioHashFormat(path, format)
		if err != nil {
			return fmt.Errorf("read-back audio hash: %w", err)
		}
		if ah != op.audioBefore {
			return fmt.Errorf("audio region changed (before %s after %s)", short(op.audioBefore), short(ah))
		}
		// Duration must still be readable and must not change.
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		st, _ := f.Stat()
		if st == nil {
			return errors.New("stat after write")
		}
		dur, derr := audio.DurationMS(path, format)
		if derr != nil || dur <= 0 {
			return fmt.Errorf("duration unreadable after write")
		}
	case "cover":
		if err := w.verifyCover(path, op); err != nil {
			return err
		}
	case "lyrics":
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if sha256Hex(b) != op.newSHA {
			return errors.New("lyrics bytes hash mismatch")
		}
		if !bytes.Equal(b, op.tempData) {
			return errors.New("lyrics bytes differ from expected")
		}
		if !scanner.HasTimeline(string(b)) {
			return errors.New("lyrics no longer contain an LRC timeline")
		}
	}
	return nil
}

func sameSnapshot(want, got snapshot, changes map[string][]string) bool {
	// Only changed fields are compared by exact expected value; all other tag
	// fields come from the pre-write snapshot and must be unchanged.
	for _, f := range []string{"title", "artists", "album", "album_artist", "year", "genre", "track_number", "disc_number"} {
		if _, changed := changes[f]; changed {
			if f == "artists" {
				if strings.Join(want.Artists, "\x00") != strings.Join(got.Artists, "\x00") {
					return false
				}
			} else if strings.Join(want.values(f), "\x00") != strings.Join(got.values(f), "\x00") {
				return false
			}
		} else if strings.Join(want.values(f), "\x00") != strings.Join(got.values(f), "\x00") {
			return false
		}
	}
	return true
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func (w *Writer) verifyCover(path string, op *fileOp) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if sha256Hex(b) != op.newSHA {
		return errors.New("cover bytes hash mismatch")
	}
	if _, err := validateImage(b); err != nil {
		return errors.New("cover decode: " + err.Error())
	}
	return nil
}

func validateImage(data []byte) (string, error) {
	if len(data) == 0 || len(data) > 10<<20 {
		return "", errors.New("image is empty or too large (max 10 MB)")
	}
	ext := ""
	switch {
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		ext = "jpg"
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}):
		ext = "png"
	case len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		ext = "webp"
	default:
		return "", errors.New("unsupported image magic (JPEG/PNG/WebP only)")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", errors.New("invalid image: " + err.Error())
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16384 || cfg.Height > 16384 {
		return "", errors.New("image dimensions are invalid")
	}
	return ext, nil
}

// findCoverExternal returns the effective external cover path/ext in Navidrome
// priority order (config cover name, cover, folder, front).
func findCoverExternal(dir, coverName string) (path, ext string, err error) {
	names, err := readDirLower(dir)
	if err != nil {
		return "", "", err
	}
	priorities := []string{"cover", "folder", "front"}
	if cn := strings.ToLower(coverName); cn != "" && cn != "cover" {
		priorities = append([]string{cn}, priorities...)
	}
	for _, base := range priorities {
		for _, e := range []string{"jpg", "jpeg", "png", "webp"} {
			if actual, ok := names[base+"."+e]; ok {
				ne := e
				if ne == "jpeg" {
					ne = "jpg"
				}
				return filepath.Join(dir, actual), ne, nil
			}
		}
	}
	return "", "", nil
}

// findCoverByName only matches the configured cover filename. This is the
// target an explicit replace/undo should touch; folder/front are never
// silently overwritten by a cover.* write.
func findCoverByName(dir, coverName string) (path, ext string, err error) {
	names, err := readDirLower(dir)
	if err != nil {
		return "", "", err
	}
	base := strings.ToLower(coverName)
	if base == "" {
		base = "cover"
	}
	for _, e := range []string{"jpg", "jpeg", "png", "webp"} {
		if actual, ok := names[base+"."+e]; ok {
			ne := e
			if ne == "jpeg" {
				ne = "jpg"
			}
			return filepath.Join(dir, actual), ne, nil
		}
	}
	return "", "", nil
}

func findLyrics(dir, base string) (string, error) {
	names, err := readDirLower(dir)
	if err != nil {
		return "", err
	}
	if actual, ok := names[strings.ToLower(base)+".lrc"]; ok {
		return filepath.Join(dir, actual), nil
	}
	return "", nil
}

func readDirLower(dir string) (map[string]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		out[strings.ToLower(e.Name())] = e.Name()
	}
	return out, nil
}

func (w *Writer) cleanupOps(ops []*fileOp, removeBackups bool) {
	for _, op := range ops {
		if op.temp != "" {
			os.Remove(op.temp)
			op.temp = ""
		}
		if removeBackups && op.backup != "" {
			os.Remove(op.backup)
			op.backup = ""
		}
	}
}

// rollbackOps restores targets that were replaced. It only overlays a target
// when its current hash equals the hash of the file we wrote; an external
// change is reported as external_conflict and never blindly overwritten.
func (w *Writer) rollbackOps(ctx context.Context, ops []*fileOp, res Result) string {
	overall := "rolled_back"
	anyFailed := false
	for i := len(ops) - 1; i >= 0; i-- {
		op := ops[i]
		if !op.replaced {
			continue
		}
		cur, err := sha256File(op.target)
		if err != nil {
			overall = stateWorse(overall, KindExternalConflict)
			_ = w.Store.UpdateIntent(ctx, op.intentID, KindExternalConflict, "", "")
			continue
		}
		if cur != op.newSHA {
			overall = stateWorse(overall, KindExternalConflict)
			_ = w.Store.UpdateIntent(ctx, op.intentID, KindExternalConflict, "", "")
			continue
		}
		if !op.original {
			if err := os.Remove(op.target); err != nil && !errors.Is(err, os.ErrNotExist) {
				anyFailed = true
				overall = stateWorse(overall, KindRestoreFailed)
				_ = w.Store.UpdateIntent(ctx, op.intentID, KindRestoreFailed, "", "")
				continue
			}
			_ = syncDir(filepath.Dir(op.target))
			_ = w.Store.UpdateIntent(ctx, op.intentID, "rolled_back", "", "")
			continue
		}
		if op.backup == "" {
			anyFailed = true
			overall = stateWorse(overall, KindRestoreFailed)
			_ = w.Store.UpdateIntent(ctx, op.intentID, KindRestoreFailed, "", "")
			continue
		}
		bh, err := sha256File(op.backup)
		if err != nil || bh != op.oldSHA {
			anyFailed = true
			overall = stateWorse(overall, KindRestoreFailed)
			_ = w.Store.UpdateIntent(ctx, op.intentID, KindRestoreFailed, "", "")
			continue
		}
		if err := w.restoreFromBackup(op); err != nil {
			anyFailed = true
			overall = stateWorse(overall, KindRestoreFailed)
			_ = w.Store.UpdateIntent(ctx, op.intentID, KindRestoreFailed, "", "")
			continue
		}
		_ = w.Store.UpdateIntent(ctx, op.intentID, "rolled_back", "", "")
	}
	if anyFailed {
		overall = stateWorse(overall, KindRestoreFailed)
	}
	if res.TrackID > 0 {
		_ = w.Store.UpdateTrackState(ctx, res.TrackID, "error", "write_failed:"+overall)
	}
	return overall
}

func stateWorse(a, b string) string {
	rank := map[string]int{KindRolledBack: 1, KindExternalConflict: 2, KindRestoreFailed: 3}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func (w *Writer) restoreFromBackup(op *fileOp) error {
	info, err := os.Stat(op.backup)
	if err != nil {
		return err
	}
	mode := info.Mode().Perm()
	if op.mode != 0 {
		mode = op.mode
	}
	tmp := filepath.Join(filepath.Dir(op.target), randomName("lyra-restore"))
	if err := copyFileSync(op.backup, tmp, mode); err != nil {
		return err
	}
	if op.uid != 0 || op.gid != 0 {
		_ = os.Chown(tmp, op.uid, op.gid)
	}
	if err := os.Rename(tmp, op.target); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := syncDir(filepath.Dir(op.target)); err != nil {
		return err
	}
	got, err := sha256File(op.target)
	if err != nil {
		return err
	}
	if got != op.oldSHA {
		return errors.New("restored file hash mismatch")
	}
	return nil
}

func changedFields(ops []*fileOp) []string {
	var out []string
	for _, op := range ops {
		switch op.kind {
		case "tag":
			for f := range op.changes {
				out = append(out, f)
			}
			if op.embed.cover != nil {
				out = append(out, "cover")
			}
			if op.embed.lyricsSet {
				out = append(out, "lyrics")
			}
		case "cover":
			out = append(out, "cover")
		case "lyrics":
			out = append(out, "lyrics")
		}
	}
	sort.Strings(out)
	return out
}

var _ = time.Second
var _ = fmt.Sprintf
var _ = catalog.Tag{}

// ValidateCover is the exported validation seam used by the worker before it
// asks the writer to touch a library-visible cover.* file.
func ValidateCoverData(data []byte) (string, error) { return validateImage(data) }

// SecureTrackPath exposes the same root-confined path resolution the writer
// uses, for read-only preview handlers.
func SecureTrackPath(root, rel string) (string, error) { return secureAudioPath(root, rel) }

// ExternalCover returns the effective external cover path in Navidrome order.
func ExternalCover(dir, coverName string) (string, string, error) {
	return findCoverExternal(dir, coverName)
}

// SidecarLyrics returns the actual .lrc path for a track basename, if any.
func SidecarLyrics(dir, base string) (string, error) { return findLyrics(dir, base) }
