package writer

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"lyra/internal/catalog"
	"lyra/internal/scanner"
)

type RecoveryResult struct {
	IntentID int64  `json:"intent_id"`
	Target   string `json:"target"`
	State    string `json:"state"`
	Detail   string `json:"detail,omitempty"`
}

// RecoverIntents must run at worker startup before any new job. It repairs
// write intents that were left by a crash: an unverified replacement is
// rolled back to its backup; a prepared-but-never-replaced intent is cleaned;
// an externally changed target is preserved and reported, never overwritten.
func (w *Writer) RecoverIntents(ctx context.Context) ([]RecoveryResult, error) {
	intents, err := w.Store.PendingIntents(ctx)
	if err != nil {
		return nil, err
	}
	var out []RecoveryResult
	for _, in := range intents {
		out = append(out, w.recoverOne(ctx, in))
	}
	return out, nil
}

func (w *Writer) recoverOne(ctx context.Context, in catalog.Intent) RecoveryResult {
	r := RecoveryResult{IntentID: in.ID, Target: in.TargetPath}
	cur, curExists, curErr := fileState(in.TargetPath)
	if curErr != nil {
		r.State = KindRestoreFailed
		r.Detail = "stat target: " + curErr.Error()
		_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
		return r
	}
	// A verifier-complete intent has already had decisions and track facts
	// recorded; only transient files remain.
	if in.State == "verified" {
		w.cleanupTemps(filepath.Dir(in.TargetPath))
		_ = w.Store.UpdateIntent(ctx, in.ID, "finished", "", "")
		r.State = "finished"
		return r
	}
	// Target already equals the pre-write backup (or the original): the
	// replacement did not take effect. Clean up without touching the target.
	if curExists && (cur == in.OldSHA256 || (in.BackupPath != "" && cur == fileHashOrEmpty(in.BackupPath))) {
		w.cleanupTemps(filepath.Dir(in.TargetPath))
		if in.BackupPath != "" {
			_ = os.Remove(in.BackupPath)
		}
		_ = w.Store.UpdateIntent(ctx, in.ID, "failed_cleanup", "", "")
		r.State = "failed_cleanup"
		return r
	}
	// Target was replaced with bytes we wrote (newSHA identifies them). If the
	// verified decision batch was already committed (crash between ledger and
	// intent finalization), finish bookkeeping instead of rolling back a write
	// that met all verification checks. The batch is transactional, so it is
	// either fully present or absent.
	if curExists && in.NewSHA256 != "" && cur == in.NewSHA256 {
		if ref, ok := w.verifiedLedgerForIntent(ctx, in); ok {
			w.reconcileFromDecisions(ctx, in, ref)
			w.refreshTrackFacts(ctx, in)
			if in.Kind == "cover" || in.Kind == "lyrics" {
				_ = w.Store.UpdateTrackSidecarFact(ctx, in.TrackID, in.Kind, true)
				if in.Kind == "cover" {
					_ = w.Store.RecalcAlbums(ctx)
				}
			}
			_ = w.Store.UpdateIntent(ctx, in.ID, "verified", "", "")
			w.cleanupTemps(filepath.Dir(in.TargetPath))
			r.State = "verified"
			return r
		}
	}
	weWrote := false
	if in.NewSHA256 != "" && curExists && cur == in.NewSHA256 {
		weWrote = true
	}
	if curExists && weWrote {
		if in.OriginalAbsent {
			if err := os.Remove(in.TargetPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				r.State = KindRestoreFailed
				r.Detail = "remove newly-created sidecar: " + err.Error()
				_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
				return r
			}
			_ = syncDir(filepath.Dir(in.TargetPath))
			if _, err := os.Lstat(in.TargetPath); err == nil {
				r.State = KindRestoreFailed
				r.Detail = "new sidecar still exists after rollback"
				_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
				return r
			}
			_ = w.Store.UpdateIntent(ctx, in.ID, "rolled_back", "", "")
			w.markTrackError(ctx, in.TrackID, "interrupted_new_sidecar_removed")
			r.State = "rolled_back"
			return r
		}
		// A pre-existing target: restore the backup only if it matches the old
		// hash. An absent/incorrect backup is restore_failed, never a guess.
		if in.BackupPath == "" || in.OldSHA256 == "" {
			r.State = KindRestoreFailed
			r.Detail = "backup reference missing for unverified replacement"
			_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
			return r
		}
		bh, err := sha256File(in.BackupPath)
		if err != nil || bh != in.OldSHA256 {
			r.State = KindRestoreFailed
			r.Detail = "rollback backup missing or hash mismatch"
			_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
			return r
		}
		op := &fileOp{kind: in.Kind, target: in.TargetPath, backup: in.BackupPath, oldSHA: in.OldSHA256, original: true}
		if info, err := os.Stat(in.TargetPath); err == nil {
			op.mode = info.Mode().Perm()
			op.uid, op.gid = owner(info)
		}
		if err := w.restoreFromBackup(op); err != nil {
			r.State = KindRestoreFailed
			r.Detail = "restore backup: " + err.Error()
			_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
			return r
		}
		_ = w.Store.UpdateIntent(ctx, in.ID, "rolled_back", "", "")
		w.markTrackError(ctx, in.TrackID, "interrupted_write_rolled_back")
		w.refreshTrackFacts(ctx, in)
		r.State = "rolled_back"
		return r
	}
	// Target missing. If this was a new-sidecar write, absence is the original
	// state and is safe. Otherwise the target disappeared behind our back.
	if !curExists {
		if in.OriginalAbsent {
			w.cleanupTemps(filepath.Dir(in.TargetPath))
			if in.BackupPath != "" {
				_ = os.Remove(in.BackupPath)
			}
			_ = w.Store.UpdateIntent(ctx, in.ID, "failed_cleanup", "", "")
			r.State = "failed_cleanup"
			return r
		}
		// For undo-remove (newSHA empty) the desired state is absence. A crash
		// before verification still restores the pre-undo backup for safety.
		if in.BackupPath != "" && in.OldSHA256 != "" {
			bh, err := sha256File(in.BackupPath)
			if err == nil && bh == in.OldSHA256 {
				op := &fileOp{kind: in.Kind, target: in.TargetPath, backup: in.BackupPath, oldSHA: in.OldSHA256, original: true}
				if info, statErr := os.Stat(in.BackupPath); statErr == nil {
					op.mode = info.Mode().Perm()
				}
				if err := w.restoreFromBackup(op); err == nil {
					_ = w.Store.UpdateIntent(ctx, in.ID, "rolled_back", "", "")
					w.markTrackError(ctx, in.TrackID, "interrupted_write_rolled_back")
					w.refreshTrackFacts(ctx, in)
					r.State = "rolled_back"
					return r
				}
			}
		}
		r.State = KindRestoreFailed
		r.Detail = "target missing and no valid backup"
		_ = w.Store.UpdateIntent(ctx, in.ID, KindRestoreFailed, "", "")
		return r
	}
	// Target exists but is neither our new bytes nor the backup: someone else
	// changed it. Preserve the scene and the backup.
	r.State = KindExternalConflict
	r.Detail = "target does not match this intent; preserved for manual inspection"
	_ = w.Store.UpdateIntent(ctx, in.ID, KindExternalConflict, "", "")
	return r
}

func fileState(path string) (hash string, exists bool, err error) {
	if _, err := os.Lstat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	h, err := sha256File(path)
	if err != nil {
		return "", true, err
	}
	return h, true, nil
}

func fileHashOrEmpty(path string) string {
	h, err := sha256File(path)
	if err != nil {
		return ""
	}
	return h
}

func (w *Writer) cleanupTemps(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasPrefix(e.Name(), ".lyra-tmp-") || strings.HasPrefix(e.Name(), ".lyra-restore-") || strings.HasPrefix(e.Name(), ".lyra-undo-") {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

func (w *Writer) markTrackError(ctx context.Context, trackID int64, reason string) {
	if trackID > 0 {
		_ = w.Store.UpdateTrackState(ctx, trackID, "error", reason)
	}
}

func (w *Writer) refreshTrackFacts(ctx context.Context, in catalog.Intent) {
	if in.Kind != "tag" && !strings.HasPrefix(in.Kind, "undo-tag") {
		return
	}
	t, err := w.Store.GetTrack(ctx, in.TrackID)
	if err != nil {
		return
	}
	// Only refresh if the intent target is the audio file, not a sidecar.
	ap, err := secureAudioPath(t.Root, t.RelPath)
	if err != nil || ap != in.TargetPath {
		return
	}
	info, err := os.Lstat(ap)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return
	}
	_ = w.Store.UpdateTrackFileFacts(ctx, t.ID, scanner.FileSig(t.RelPath, fileInode(info), info.Size(), info.ModTime().UnixNano()), info.ModTime().UnixNano(), info.Size(), fileInode(info))
}

// verifiedLedgerForIntent finds a committed, verified decision batch that
// describes this exact target/backup/new-byte combination.
func (w *Writer) verifiedLedgerForIntent(ctx context.Context, in catalog.Intent) (string, bool) {
	rows, err := w.Store.BackupRefs(ctx)
	if err != nil {
		return "", false
	}
	for _, row := range rows {
		if row.VerifyState != "verified" {
			continue
		}
		var man backupManifest
		if err := json.Unmarshal([]byte(row.BackupRef), &man); err != nil {
			continue
		}
		if man.Target == in.TargetPath && man.NewSHA256 == in.NewSHA256 && man.Backup == in.BackupPath {
			return row.BackupRef, true
		}
	}
	return "", false
}

// reconcileFromDecisions restores the DB tag provenance and sidecar state from
// a committed verified batch after a crash before the normal bookkeeping.
func (w *Writer) reconcileFromDecisions(ctx context.Context, in catalog.Intent, backupRef string) {
	ds, err := w.Store.DecisionsForTrack(ctx, in.TrackID)
	if err != nil {
		return
	}
	for _, d := range ds {
		if d.BackupRef != backupRef {
			continue
		}
		switch d.Action {
		case "tag":
			vals := parseDecisionValues(d.Field, d.NewValue)
			_ = w.Store.ReplaceTagsForField(ctx, in.TrackID, d.Field, d.Provider, vals)
		case "cover", "lyrics":
			_ = w.Store.UpdateTrackSidecarFact(ctx, in.TrackID, d.Action, true)
		}
	}
}
