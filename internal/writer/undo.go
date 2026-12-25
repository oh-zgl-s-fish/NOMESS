package writer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"lyra/internal/audio"
	"lyra/internal/catalog"
	"lyra/internal/scanner"
)

type UndoRequest struct {
	TrackID    int64
	DecisionID int64
	JobID      int64
	RunID      int64
}

// Undo restores a verified write. With the retained backup it restores bytes
// exactly (SHA-256 of the pre-write file); without one, tag values can still be
// restored through a fresh backup/temp/verify cycle, and the result says so.
func (w *Writer) Undo(ctx context.Context, req UndoRequest) (Result, error) {
	res := Result{TrackID: req.TrackID}
	d, err := w.Store.GetDecision(ctx, req.DecisionID)
	if err != nil {
		return res, opErr(KindBackupUnavailable, "decision not found")
	}
	if d.TrackID != req.TrackID {
		return res, opErr(KindBackupUnavailable, "decision belongs to another track")
	}
	if d.VerifyState != "verified" {
		return res, opErr(KindBackupUnavailable, "decision was not verified")
	}
	if d.UndoState != "" {
		return res, opErr(KindBackupUnavailable, "decision is already "+d.UndoState)
	}
	var man backupManifest
	if d.BackupRef != "" {
		if err := json.Unmarshal([]byte(d.BackupRef), &man); err != nil {
			return res, opErr(KindBackupUnavailable, "invalid backup reference")
		}
	}
	t, err := w.Store.GetTrack(ctx, req.TrackID)
	if err != nil {
		return res, opErr(KindFileChanged, "track not found")
	}
	// Resolve the target from the current track, not an arbitrary path from
	// JSON. This keeps undo inside the configured root even if the DB is stale.
	audioPath, err := secureAudioPath(t.Root, t.RelPath)
	if err != nil {
		return res, opErr(KindFileChanged, err.Error())
	}
	if man.Target == "" {
		man.Target = audioPath
	}
	switch d.Action {
	case "tag":
		if man.Target != audioPath {
			return res, opErr(KindFileChanged, "backup target does not match track")
		}
	case "cover", "lyrics":
		if !withinPath(filepath.Dir(audioPath), man.Target) {
			return res, opErr(KindFileChanged, "backup target escapes track directory")
		}
	default:
		return res, opErr(KindBackupUnavailable, "unsupported decision action")
	}
	// The target must still be exactly what we wrote; otherwise a later
	// external edit or another writer owns it and undo must not clobber it.
	if man.NewSHA256 != "" {
		cur, err := sha256File(man.Target)
		if err != nil {
			return res, opErr(KindFileChanged, "target is missing")
		}
		if cur != man.NewSHA256 {
			return res, opErr(KindFileChanged, "target changed since the write")
		}
	}
	// Byte-level path first.
	if man.OriginalAbsent {
		if man.Target == "" {
			return res, opErr(KindFileChanged, "missing target for sidecar undo")
		}
		// If present, it must still be our written bytes (checked above); remove.
		if _, err := os.Lstat(man.Target); err == nil {
			if err := w.removeRestore(ctx, req, t, man, d); err != nil {
				_ = w.Store.MarkDecisionUndoFailed(ctx, d.ID)
				return res, err
			}
			_ = w.Store.MarkDecisionsUndoneByBackup(ctx, d.BackupRef)
			_ = w.Store.MarkDecisionUndone(ctx, d.ID)
			if d.Action == "cover" || d.Action == "lyrics" {
				if man.Target == audioPath {
					_ = w.Store.UpdateTrackEmbeddedFact(ctx, req.TrackID, d.Action, false)
				} else {
					_ = w.Store.UpdateTrackSidecarFact(ctx, req.TrackID, d.Action, false)
				}
				if d.Action == "cover" {
					_ = w.Store.RecalcAlbums(ctx)
				}
			}
			res.VerifyState = "restored"
			res.ByteExact = true
			res.Changed = []string{d.Action}
			return res, nil
		}
		// Already absent. Nothing to remove.
		_ = w.Store.MarkDecisionUndone(ctx, d.ID)
		res.VerifyState = "restored"
		res.ByteExact = true
		return res, nil
	}
	if man.Backup != "" {
		if _, err := os.Stat(man.Backup); err == nil {
			if err := w.restoreUndo(ctx, req, t, man, d); err != nil {
				_ = w.Store.MarkDecisionUndoFailed(ctx, d.ID)
				return res, err
			}
			_ = w.Store.MarkDecisionsUndoneByBackup(ctx, d.BackupRef)
			_ = w.Store.MarkDecisionUndone(ctx, d.ID)
			res.VerifyState = "restored"
			res.ByteExact = true
			res.Changed = []string{d.Action}
			if d.Action == "tag" {
				if st, err := os.Stat(audioPath); err == nil {
					inode := fileInode(st)
					sig := scanner.FileSig(t.RelPath, inode, st.Size(), st.ModTime().UnixNano())
					_ = w.Store.UpdateTrackFileFacts(ctx, req.TrackID, sig, st.ModTime().UnixNano(), st.Size(), inode)
				}
				w.restoreTagsFromLedger(ctx, req.TrackID, d.BackupRef)
			} else {
				if man.Target == audioPath {
					_ = w.Store.UpdateTrackEmbeddedFact(ctx, req.TrackID, d.Action, false)
				} else {
					_ = w.Store.UpdateTrackSidecarFact(ctx, req.TrackID, d.Action, true)
				}
				if d.Action == "cover" {
					_ = w.Store.RecalcAlbums(ctx)
				}
			}
			w.insertUndoDecision(ctx, req, d, man.NewSHA256, man.OldSHA256)
			return res, nil
		}
	}
	// No retainable backup: tag values can be restored explicitly; sidecar
	// bytes cannot be reconstructed.
	if d.Action != "tag" {
		_ = w.Store.MarkDecisionUndoFailed(ctx, d.ID)
		return res, opErr(KindBackupUnavailable, "retained backup is unavailable; sidecar bytes cannot be reconstructed")
	}
	vals := parseDecisionValues(d.Field, d.OldValue)
	r, err := w.Apply(ctx, Request{
		TrackID: req.TrackID, Mode: "force", Fields: map[string][]string{d.Field: vals},
		Provider: "undo", JobID: req.JobID, RunID: req.RunID, RequestedBy: "undo",
	})
	if err != nil {
		_ = w.Store.MarkDecisionUndoFailed(ctx, d.ID)
		return res, err
	}
	_ = w.Store.MarkDecisionUndone(ctx, d.ID)
	res.VerifyState = "restored"
	res.ByteExact = false
	res.VerifyDetail = "tag value restored; byte-exact restore unavailable (backup not retained)"
	res.Changed = []string{d.Field}
	res.DecisionIDs = r.DecisionIDs
	return res, nil
}

func parseDecisionValues(field, s string) []string {
	if field == "artists" {
		var vals []string
		if json.Unmarshal([]byte(s), &vals) == nil {
			return vals
		}
	}
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return []string{s}
}

// backupCurrent creates a rollback snapshot of the current target before an
// undo is applied. The returned op has oldSHA set to the current bytes.
func (w *Writer) backupCurrent(target, kind string) (*fileOp, error) {
	info, err := os.Lstat(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	cur, err := sha256File(target)
	if err != nil {
		return nil, err
	}
	op := &fileOp{kind: kind, target: target, original: true, oldSHA: cur, mode: info.Mode().Perm()}
	op.uid, op.gid = owner(info)
	if err := w.backup(op); err != nil {
		return nil, err
	}
	return op, nil
}

func (w *Writer) removeRestore(ctx context.Context, req UndoRequest, t catalog.Track, man backupManifest, d catalog.Decision) error {
	pre, err := w.backupCurrent(man.Target, "undo-remove-"+d.Action)
	if err != nil {
		return opErr(KindBackupFailed, "pre-undo backup: "+err.Error())
	}
	if pre == nil {
		return opErr(KindFileChanged, "target disappeared before undo")
	}
	in := catalog.Intent{TrackID: req.TrackID, TargetPath: man.Target, Kind: "undo-remove", JobID: req.JobID,
		BackupPath: pre.backup, OldSHA256: man.NewSHA256, NewSHA256: "", State: "prepared"}
	id, err := w.Store.InsertIntent(ctx, in)
	if err != nil {
		os.Remove(pre.backup)
		return opErr(KindBackupFailed, "write intent: "+err.Error())
	}
	if err := os.Remove(man.Target); err != nil {
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		os.Remove(pre.backup)
		return opErr(KindRestoreFailed, "remove sidecar: "+err.Error())
	}
	if err := syncDir(filepath.Dir(man.Target)); err != nil {
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		return opErr(KindRestoreFailed, "fsync dir: "+err.Error())
	}
	if _, err := os.Lstat(man.Target); err == nil {
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		return opErr(KindRestoreFailed, "sidecar still exists after removal")
	}
	_ = w.Store.UpdateIntent(ctx, id, "verified", "", "")
	os.Remove(pre.backup)
	w.insertUndoDecision(ctx, req, d, man.NewSHA256, "")
	return nil
}

func (w *Writer) restoreUndo(ctx context.Context, req UndoRequest, t catalog.Track, man backupManifest, d catalog.Decision) error {
	// Back up the current (post-write) target so a crash during undo is
	// recoverable and so the undo itself obeys backup-before-write.
	pre, err := w.backupCurrent(man.Target, "undo-"+d.Action)
	if err != nil {
		return opErr(KindBackupFailed, "pre-undo backup: "+err.Error())
	}
	if pre == nil {
		return opErr(KindFileChanged, "target disappeared before undo")
	}
	info, _ := os.Stat(man.Target)
	mode := os.FileMode(0o644)
	uid, gid := 0, 0
	if info != nil {
		mode = info.Mode().Perm()
		uid, gid = owner(info)
	}
	oldBackup := man.Backup
	if _, err := os.Stat(oldBackup); err != nil {
		os.Remove(pre.backup)
		return opErr(KindBackupUnavailable, "retained pre-write backup is missing")
	}
	oldHash, err := sha256File(oldBackup)
	if err != nil || oldHash != man.OldSHA256 {
		os.Remove(pre.backup)
		return opErr(KindBackupUnavailable, "retained backup hash mismatch")
	}
	in := catalog.Intent{TrackID: req.TrackID, TargetPath: man.Target, Kind: "undo-" + d.Action, JobID: req.JobID,
		BackupPath: pre.backup, OldSHA256: man.NewSHA256, NewSHA256: man.OldSHA256, State: "prepared"}
	id, err := w.Store.InsertIntent(ctx, in)
	if err != nil {
		os.Remove(pre.backup)
		return opErr(KindBackupFailed, "write intent: "+err.Error())
	}
	tmp := filepath.Join(filepath.Dir(man.Target), randomName("lyra-undo"))
	if err := copyFileSync(oldBackup, tmp, mode); err != nil {
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		os.Remove(pre.backup)
		return opErr(KindRestoreFailed, "copy retained backup: "+err.Error())
	}
	if uid != 0 || gid != 0 {
		_ = os.Chown(tmp, uid, gid)
	}
	if err := os.Rename(tmp, man.Target); err != nil {
		os.Remove(tmp)
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		os.Remove(pre.backup)
		return opErr(KindRestoreFailed, "replace target: "+err.Error())
	}
	if err := syncDir(filepath.Dir(man.Target)); err != nil {
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		return opErr(KindRestoreFailed, "fsync dir: "+err.Error())
	}
	got, err := sha256File(man.Target)
	if err != nil || got != man.OldSHA256 {
		_ = w.Store.UpdateIntent(ctx, id, "rolled_back", "", "")
		return opErr(KindRestoreFailed, "restored file hash mismatch")
	}
	_ = w.Store.UpdateIntent(ctx, id, "verified", "", "")
	os.Remove(pre.backup)
	return nil
}

func (w *Writer) insertUndoDecision(ctx context.Context, req UndoRequest, d catalog.Decision, oldv, newv string) {
	_, _ = w.Store.InsertDecision(ctx, catalog.Decision{
		TrackID: req.TrackID, Action: "undo", Field: d.Field, OldValue: oldv, NewValue: newv,
		Provider: "undo", AppliedNS: w.now().UnixNano(), VerifyState: "verified",
		VerifyDetail: "undo restored previous version", UndoState: "undone", RunID: req.RunID,
	})
}

var _ = fmt.Sprintf
var _ = audio.AudioHash

// restoreTagsFromLedger restores every tag field belonging to the same
// verified write batch. The audio file bytes are already restored; this keeps
// the DB track_tags (the API's source of truth) in step with them, including
// multi-value artists and fields that were previously empty (removed). The
// original source is preserved via decisions.old_source when known.
func (w *Writer) restoreTagsFromLedger(ctx context.Context, trackID int64, backupRef string) {
	if backupRef == "" {
		return
	}
	ds, err := w.Store.DecisionsForTrack(ctx, trackID)
	if err != nil {
		return
	}
	for _, d := range ds {
		if d.BackupRef != backupRef || d.Action != "tag" || d.VerifyState != "verified" {
			continue
		}
		src := d.OldSource
		if src == "" {
			// Older ledgers did not record old_source. The restored bytes are
			// embedded tags, so use the truthful default rather than guessing.
			src = "embedded"
		}
		vals := parseDecisionValues(d.Field, d.OldValue)
		_ = w.Store.ReplaceTagsForField(ctx, trackID, d.Field, src, vals)
	}
}
