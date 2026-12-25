// Package writer is the only package allowed to modify library files. It
// enforces the fixed sequence: precheck -> backup -> temp -> verify temp ->
// intent -> replace -> verify final -> (rollback on any failure). None of these
// steps is configurable off.
package writer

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

	"lyra/internal/audio"
	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/scanner"
)

const (
	KindFileChanged       = "file_changed"
	KindBackupFailed      = "backup_failed"
	KindVerifyFailedPre   = "verify_failed_pre"
	KindBackupUnavailable = "undo_unavailable"
	KindRolledBack        = "rolled_back"
	KindRestoreFailed     = "restore_failed"
	KindExternalConflict  = "external_conflict"
	KindUnsupported       = "unsupported"
	KindHardlink          = "nlink_gt_1"
	KindReadOnly          = "read_only"
	KindCoverConflict     = "cover_extension_conflict"
	KindInvalid           = "invalid_request"
	KindNoOp              = "noop"
)

type OpError struct {
	Kind        string
	Msg         string
	Err         error
	VerifyState string
}

func (e *OpError) Error() string {
	if e.Msg != "" {
		return e.Kind + ": " + e.Msg
	}
	if e.Err != nil {
		return e.Kind + ": " + e.Err.Error()
	}
	return e.Kind
}
func (e *OpError) Unwrap() error { return e.Err }

func opErr(kind, msg string) *OpError { return &OpError{Kind: kind, Msg: msg} }

type Writer struct {
	Store  *catalog.Store
	Config config.Write
	// InjectVerifyFailure is a test-only seam. It is named "Inject" to make
	// accidental production use obvious; it is never set by the CLI.
	InjectVerifyFailure func(stage, kind, target string) error
	// InjectBackupFailure lets tests prove that a missing/failed backup stops
	// the write before any temporary or target mutation.
	InjectBackupFailure func(kind, target string) error
	Now                 func() time.Time
}

type CoverInput struct{ Data []byte }
type LyricsInput struct{ Text string }

type Request struct {
	TrackID             int64
	ExpectedFileSig     string
	Mode                string // fill (automatic) | force (explicit/manual)
	Fields              map[string][]string
	Cover               *CoverInput
	Lyrics              *LyricsInput
	CoverTarget         string // embedded | sidecar (empty = sidecar)
	LyricsTarget        string // embedded | sidecar (empty = sidecar)
	AllowExternalChange bool   // second-confirmed manual overwrite of an external file edit
	Provider            string
	CandidateID         int64
	RuleSHA             string
	CoverProvider       string
	CoverCandidateID    int64
	CoverRuleSHA        string
	LyricsProvider      string
	LyricsCandidateID   int64
	LyricsRuleSHA       string
	JobID               int64
	RunID               int64
	RequestedBy         string
}

type Result struct {
	TrackID      int64    `json:"track_id"`
	DecisionIDs  []int64  `json:"decision_ids"`
	VerifyState  string   `json:"verify_state"`
	VerifyDetail string   `json:"verify_detail"`
	Changed      []string `json:"changed"`
	ByteExact    bool     `json:"byte_exact,omitempty"`
}

type fileOp struct {
	kind            string // tag, cover, lyrics
	target          string
	audioPath       string
	original        bool
	backup          string
	oldSHA          string
	newSHA          string
	audioBefore     string
	audioAfter      string
	audioHashBefore string
	mode            os.FileMode
	uid, gid        int
	temp            string
	changes         map[string][]string // tags only
	embed           embeddedMedia       // optional in-file cover/lyrics
	oldSources      map[string]string
	before          snapshot
	coverExt        string
	lyricsText      string
	tempData        []byte
	backupManifest  backupManifest
	intentID        int64
	replaced        bool
}

type backupManifest struct {
	Kind            string `json:"kind"`
	Target          string `json:"target"`
	Backup          string `json:"backup,omitempty"`
	OriginalAbsent  bool   `json:"original_absent"`
	OldSHA256       string `json:"old_sha256,omitempty"`
	NewSHA256       string `json:"new_sha256,omitempty"`
	AudioHashBefore string `json:"audio_hash_before,omitempty"`
	AudioHashAfter  string `json:"audio_hash_after,omitempty"`
	Mode            uint32 `json:"mode,omitempty"`
	TrackID         int64  `json:"track_id"`
}

var validFields = map[string]bool{
	"title": true, "artists": true, "album": true, "album_artist": true,
	"year": true, "genre": true, "track_number": true, "disc_number": true,
}

func (w *Writer) now() time.Time {
	if w.Now != nil {
		return w.Now()
	}
	return time.Now()
}

func normalizeField(field string, vals []string) ([]string, error) {
	if !validFields[field] {
		return nil, opErr(KindInvalid, "unknown tag field "+field)
	}
	var out []string
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if len(v) > 1024 || strings.ContainsAny(v, "\x00\r\n") {
			return nil, opErr(KindInvalid, "field "+field+" contains invalid characters or is too long")
		}
		out = append(out, v)
	}
	if field != "artists" && len(out) > 1 {
		out = out[:1]
	}
	if field == "artists" && len(out) > 32 {
		return nil, opErr(KindInvalid, "too many artists")
	}
	if field == "year" && len(out) == 1 {
		if len(out[0]) != 4 {
			return nil, opErr(KindInvalid, "year must be YYYY")
		}
		for _, r := range out[0] {
			if r < '0' || r > '9' {
				return nil, opErr(KindInvalid, "year must be YYYY")
			}
		}
	}
	return out, nil
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func decisionValue(field string, vals []string) string {
	if field == "artists" {
		b, _ := json.Marshal(vals)
		return string(b)
	}
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

// Apply runs one library write. It is called only by the worker after the
// notice gate and job/track preconditions have been checked. A failure after
// the operation starts is always accompanied by a ledger decision where one
// can be recorded, and by an attempted rollback.
func (w *Writer) Apply(ctx context.Context, req Request) (Result, error) {
	res := Result{TrackID: req.TrackID}
	if req.TrackID <= 0 {
		return res, opErr(KindInvalid, "missing track id")
	}
	if req.Mode != "fill" && req.Mode != "force" {
		return res, opErr(KindInvalid, "mode must be fill or force")
	}
	if req.Lyrics != nil && strings.ToLower(req.LyricsTarget) != "embedded" && !w.Config.LyricsSidecar {
		return res, opErr(KindUnsupported, "lyrics sidecar writes are disabled by config")
	}
	t, err := w.Store.GetTrack(ctx, req.TrackID)
	if err != nil {
		return res, opErr(KindFileChanged, "track not found")
	}
	audioPath, err := secureAudioPath(t.Root, t.RelPath)
	if err != nil {
		return res, opErr(KindInvalid, err.Error())
	}
	if err := w.precheck(ctx, t, audioPath, req.ExpectedFileSig, req.AllowExternalChange); err != nil {
		return res, err
	}
	before, err := readSnapshot(audioPath)
	if err != nil {
		return res, opErr(KindUnsupported, "read tags: "+err.Error())
	}
	oldSources := map[string]string{}
	if oldTags, terr := w.Store.Tags(ctx, req.TrackID); terr == nil {
		for _, tag := range oldTags {
			if _, ok := oldSources[tag.Field]; !ok {
				oldSources[tag.Field] = tag.Source
			}
		}
	}
	format, ok := audio.FormatFromPath(audioPath)
	if !ok || (format != audio.FLAC && format != audio.MP3) {
		return res, opErr(KindUnsupported, "v1 writes only FLAC and MP3 tags")
	}
	// Plan tag changes.
	changes := map[string][]string{}
	for field, vals := range req.Fields {
		nv, err := normalizeField(field, vals)
		if err != nil {
			return res, err
		}
		old := before.values(field)
		if req.Mode == "fill" {
			if len(old) > 0 || len(nv) == 0 {
				continue
			}
		} else if sameStrings(old, nv) {
			continue
		}
		changes[field] = nv
	}
	var ops []*fileOp
	embed := embeddedMedia{}
	// Plan cover.
	if req.Cover != nil {
		ext, err := validateImage(req.Cover.Data)
		if err != nil {
			return res, opErr(KindInvalid, "cover: "+err.Error())
		}
		dir := filepath.Dir(audioPath)
		existingAny, _, err := findCoverExternal(dir, w.coverName())
		if err != nil {
			return res, opErr(KindInvalid, err.Error())
		}
		existing, existingExt, err := findCoverByName(dir, w.coverName())
		if err != nil {
			return res, opErr(KindInvalid, err.Error())
		}
		if req.Mode == "fill" && (before.EmbeddedCover || existingAny != "") {
			// Automatic scraping only fills an empty cover. Navidrome already
			// sees the embedded/external cover; do not create an overriding one.
		} else if useEmbedded(req.CoverTarget, format) {
			embed.cover = append([]byte(nil), req.Cover.Data...)
			embed.coverMIME = coverMIME(ext)
		} else {
			target := existing
			if target == "" {
				target = filepath.Join(dir, w.coverName()+"."+ext)
			} else if existingExt != ext {
				return res, opErr(KindCoverConflict, fmt.Sprintf("existing cover is %s; choose a different cover explicitly", filepath.Base(existing)))
			}
			newHash := sha256Hex(req.Cover.Data)
			oldInfo, statErr := os.Lstat(target)
			exists := statErr == nil
			if exists {
				oldHash, err := sha256File(target)
				if err != nil {
					return res, opErr(KindFileChanged, err.Error())
				}
				if req.Mode == "force" && oldHash == newHash {
					// No-op replace.
				} else {
					op, err := w.planSidecar(target, dir, "cover", req.Cover.Data, oldHash, newHash, oldInfo)
					if err != nil {
						return res, err
					}
					ops = append(ops, op)
				}
			} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
				return res, opErr(KindInvalid, statErr.Error())
			} else {
				op, err := w.planSidecar(target, dir, "cover", req.Cover.Data, "", newHash, nil)
				if err != nil {
					return res, err
				}
				ops = append(ops, op)
			}
		}
	}
	// Plan lyrics.
	if req.Lyrics != nil {
		text := req.Lyrics.Text
		if len(text) > 2<<20 {
			return res, opErr(KindInvalid, "lyrics too large")
		}
		if !scanner.HasTimeline(text) {
			return res, opErr(KindInvalid, "lyrics have no LRC timeline (plain_text_not_written)")
		}
		dir := filepath.Dir(audioPath)
		base := strings.TrimSuffix(filepath.Base(audioPath), filepath.Ext(audioPath))
		existing, _ := findLyrics(dir, base)
		if req.Mode == "fill" && (before.Lyrics != "" || existing != "") {
			// Existing embedded or sidecar lyrics are never overwritten by auto.
		} else if useEmbedded(req.LyricsTarget, format) {
			embed.lyrics = text
			embed.lyricsSet = true
		} else {
			target := existing
			if target == "" {
				target = filepath.Join(dir, base+".lrc")
			}
			newHash := sha256Hex([]byte(text))
			oldInfo, statErr := os.Lstat(target)
			exists := statErr == nil
			if exists {
				oldHash, err := sha256File(target)
				if err != nil {
					return res, opErr(KindFileChanged, err.Error())
				}
				if oldHash != newHash {
					op, err := w.planSidecar(target, dir, "lyrics", []byte(text), oldHash, newHash, oldInfo)
					if err != nil {
						return res, err
					}
					op.lyricsText = text
					ops = append(ops, op)
				}
			} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
				return res, opErr(KindInvalid, statErr.Error())
			} else {
				op, err := w.planSidecar(target, dir, "lyrics", []byte(text), "", newHash, nil)
				if err != nil {
					return res, err
				}
				op.lyricsText = text
				ops = append(ops, op)
			}
		}
	}
	// One in-file tag operation carries text tags plus any embedded media.
	if len(changes) > 0 || embed.cover != nil || embed.lyricsSet {
		info, err := os.Lstat(audioPath)
		if err != nil {
			return res, opErr(KindFileChanged, err.Error())
		}
		full, err := sha256File(audioPath)
		if err != nil {
			return res, opErr(KindBackupFailed, "hash audio: "+err.Error())
		}
		ah, ahErr := audio.AudioHash(audioPath)
		if ahErr != nil {
			return res, opErr(KindUnsupported, "audio-region hash: "+ahErr.Error())
		}
		uid, gid := owner(info)
		ops = append(ops, &fileOp{
			kind: "tag", target: audioPath, audioPath: audioPath, original: true,
			oldSHA: full, audioBefore: ah, audioHashBefore: ah, mode: info.Mode().Perm(),
			uid: uid, gid: gid, changes: changes, embed: embed, oldSources: oldSources, before: before,
		})
	}
	if len(ops) == 0 {
		res.VerifyState = "verified"
		res.VerifyDetail = "no change required (fill mode)"
		return res, nil
	}

	// 1. A write intent is durable BEFORE any backup, temp, or target work.
	// Recovery can therefore see an intent even when the process dies during
	// backup/temp creation, and can clean its hidden temp/backup files.
	for _, op := range ops {
		in := catalog.Intent{
			TrackID: req.TrackID, TargetPath: op.target, Kind: op.kind, JobID: req.JobID,
			OriginalAbsent: !op.original, AudioHashBefore: op.audioHashBefore,
			OldSHA256: op.oldSHA, State: "preparing",
		}
		id, err := w.Store.InsertIntent(ctx, in)
		if err != nil {
			w.cleanupOps(ops, true)
			return res, &OpError{Kind: KindBackupFailed, Msg: "write intent: " + err.Error()}
		}
		op.intentID = id
	}
	failCleanup := func() {
		for _, op := range ops {
			if op.intentID > 0 {
				_ = w.Store.UpdateIntent(ctx, op.intentID, "failed_cleanup", "", "")
			}
		}
	}
	// 2. Backups. No temp or replacement happens unless every backup succeeds.
	for _, op := range ops {
		if err := w.backup(op); err != nil {
			w.cleanupOps(ops, true)
			failCleanup()
			return res, err
		}
		_ = w.Store.SetIntentBackup(ctx, op.intentID, op.backup)
	}
	// 3. Temp file + pre-replace verification. The temp hashes are recorded
	// before the formal target replacement so a crash after rename is
	// identifiable as "our unverified bytes".
	for _, op := range ops {
		temp, err := w.makeTemp(op)
		if err != nil {
			w.cleanupOps(ops, true)
			failCleanup()
			return res, err
		}
		op.temp = temp
		_ = w.Store.SetIntentPrepared(ctx, op.intentID, op.newSHA, op.audioAfter)
		if err := w.verifyFile(op, temp, "temp"); err != nil {
			os.Remove(temp)
			op.temp = ""
			w.cleanupOps(ops, true)
			failCleanup()
			return res, &OpError{Kind: KindVerifyFailedPre, Msg: err.Error(), VerifyState: "verify_failed_pre"}
		}
	}
	// 4. Re-check targets and atomically replace.
	for i, op := range ops {
		if err := w.checkStillExpected(op); err != nil {
			w.rollbackOps(ctx, ops[:i], res)
			for _, untouched := range ops[i:] {
				_ = w.Store.UpdateIntent(ctx, untouched.intentID, "failed_cleanup", "", "")
			}
			w.cleanupOps(ops, false)
			return res, err
		}
		if err := os.Rename(op.temp, op.target); err != nil {
			w.rollbackOps(ctx, ops[:i], res)
			for _, untouched := range ops[i:] {
				_ = w.Store.UpdateIntent(ctx, untouched.intentID, "failed_cleanup", "", "")
			}
			w.cleanupOps(ops, false)
			return res, opErr(KindBackupFailed, "replace "+filepath.Base(op.target)+": "+err.Error())
		}
		op.temp = ""
		op.replaced = true
		_ = w.Store.UpdateIntent(ctx, op.intentID, "written", "", "")
		if err := syncDir(filepath.Dir(op.target)); err != nil {
			w.rollbackOps(ctx, ops[:i+1], res)
			for _, untouched := range ops[i+1:] {
				_ = w.Store.UpdateIntent(ctx, untouched.intentID, "failed_cleanup", "", "")
			}
			w.cleanupOps(ops, false)
			return res, opErr(KindBackupFailed, "fsync dir: "+err.Error())
		}
	}
	// 6. Independent final verification.
	var verifyErr error
	for _, op := range ops {
		if err := w.verifyFile(op, op.target, "final"); err != nil {
			verifyErr = err
			break
		}
	}
	if verifyErr != nil {
		state := w.rollbackOps(ctx, ops, res)
		// Record failed decisions with the actual verify/rollback state.
		ids, _ := w.recordDecisions(ctx, req, ops, state, verifyErr.Error(), false)
		res.DecisionIDs = append(res.DecisionIDs, ids...)
		res.VerifyState = state
		res.VerifyDetail = verifyErr.Error()
		w.cleanupOps(ops, false)
		return res, &OpError{Kind: state, Msg: verifyErr.Error(), VerifyState: state}
	}
	// 7. Success bookkeeping.
	ids, err := w.recordDecisions(ctx, req, ops, "verified", "", true)
	if err != nil {
		// The files are valid but the ledger failed. Do not claim success.
		state := w.rollbackOps(ctx, ops, res)
		res.VerifyState = state
		res.VerifyDetail = "ledger write failed: " + err.Error()
		return res, &OpError{Kind: state, Msg: "ledger write failed: " + err.Error(), VerifyState: state}
	}
	res.DecisionIDs = ids
	res.VerifyState = "verified"
	res.Changed = changedFields(ops)
	// Update durable file facts and tag provenance.
	for _, op := range ops {
		switch op.kind {
		case "tag":
			if op.embed.cover != nil {
				_ = w.Store.UpdateTrackEmbeddedFact(ctx, req.TrackID, "cover", true)
			}
			if op.embed.lyricsSet {
				_ = w.Store.UpdateTrackEmbeddedFact(ctx, req.TrackID, "lyrics", true)
			}
			for field, vals := range op.changes {
				src := req.Provider
				if src == "" {
					src = "manual"
				}
				if err := w.Store.ReplaceTagsForField(ctx, req.TrackID, field, src, vals); err != nil {
					res.VerifyDetail = "tag row update: " + err.Error()
				}
			}
			if st, err := os.Stat(op.target); err == nil {
				inode := fileInode(st)
				sig := scanner.FileSig(t.RelPath, inode, st.Size(), st.ModTime().UnixNano())
				_ = w.Store.UpdateTrackFileFacts(ctx, req.TrackID, sig, st.ModTime().UnixNano(), st.Size(), inode)
			}
		case "cover":
			_ = w.Store.UpdateTrackSidecarFact(ctx, req.TrackID, "cover", true)
		case "lyrics":
			_ = w.Store.UpdateTrackSidecarFact(ctx, req.TrackID, "lyrics", true)
		}
		_ = w.Store.UpdateIntent(ctx, op.intentID, "verified", "", "")
	}
	hasCover := false
	for _, op := range ops {
		op.temp = ""
		if op.kind == "cover" {
			hasCover = true
		}
	}
	if hasCover {
		_ = w.Store.RecalcAlbums(ctx)
	}
	// 8. Retain or remove backups after success.
	if !w.Config.RetainBackups {
		for _, op := range ops {
			if op.backup != "" {
				_ = os.Remove(op.backup)
			}
		}
	}
	return res, nil
}

func useEmbedded(target string, format audio.Format) bool {
	return target == "embedded" && (format == audio.FLAC || format == audio.MP3)
}

func coverMIME(ext string) string {
	switch strings.ToLower(ext) {
	case "png":
		return "image/png"
	case "webp":
		return "image/webp"
	default:
		return "image/jpeg"
	}
}

func (w *Writer) coverName() string {
	if strings.TrimSpace(w.Config.CoverName) == "" {
		return "cover"
	}
	return w.Config.CoverName
}

func (w *Writer) precheck(ctx context.Context, t catalog.Track, audioPath, expectedSig string, allowExternalChange bool) error {
	info, err := os.Lstat(audioPath)
	if err != nil {
		return opErr(KindFileChanged, "library file is missing")
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return opErr(KindInvalid, "library file is a symlink")
	}
	if !info.Mode().IsRegular() {
		return opErr(KindInvalid, "library file is not a regular file")
	}
	if info.Mode().Perm()&0o222 == 0 {
		return opErr(KindReadOnly, "library file is read-only")
	}
	if nlink(info) > 1 {
		return opErr(KindHardlink, "refusing to replace a file with multiple hard links")
	}
	st := info.Sys().(*syscall.Stat_t)
	current := scanner.FileSig(t.RelPath, int64(st.Ino), info.Size(), info.ModTime().UnixNano())
	if allowExternalChange {
		// The user confirmed a second time after an external edit. Still keep
		// the path/symlink/ownership guards above, but allow the write to
		// replace the externally-changed file and refresh file facts after it.
		return nil
	}
	if t.FileSig == "" || current != t.FileSig {
		return opErr(KindFileChanged, "file changed since scan")
	}
	if expectedSig != "" && expectedSig != current {
		return opErr(KindFileChanged, "file signature no longer matches the submitted one")
	}
	if info.ModTime().UnixNano() != t.MtimeNS || info.Size() != t.Size {
		return opErr(KindFileChanged, "file changed since scan")
	}
	return nil
}

// TrackFileChanged reports whether the on-disk file no longer matches the
// catalog signature. Handlers use it to visit the confirmation path before
// queueing a manual write, rather than letting the worker fail silently later.
func TrackFileChanged(t catalog.Track) (bool, error) {
	path, err := secureAudioPath(t.Root, t.RelPath)
	if err != nil {
		return false, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return false, errors.New("library file is not a regular file")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false, errors.New("cannot stat library file")
	}
	current := scanner.FileSig(t.RelPath, int64(st.Ino), info.Size(), info.ModTime().UnixNano())
	return t.FileSig == "" || current != t.FileSig || info.ModTime().UnixNano() != t.MtimeNS || info.Size() != t.Size, nil
}

func (w *Writer) planSidecar(target, dir, kind string, data []byte, oldHash, newHash string, oldInfo os.FileInfo) (*fileOp, error) {
	op := &fileOp{kind: kind, target: target, original: oldInfo != nil, oldSHA: oldHash,
		newSHA: newHash, tempData: data, mode: 0o644}
	if oldInfo != nil {
		if oldInfo.Mode().Perm()&0o222 == 0 {
			return nil, opErr(KindReadOnly, "existing sidecar is read-only")
		}
		if nlink(oldInfo) > 1 {
			return nil, opErr(KindHardlink, "existing sidecar has multiple hard links")
		}
		op.mode = oldInfo.Mode().Perm()
		op.uid, op.gid = owner(oldInfo)
	}
	return op, nil
}

// tempData is a transient writer field for sidecars; it is not persisted.
// Declared separately to keep fileOp's core fields easy to read.
