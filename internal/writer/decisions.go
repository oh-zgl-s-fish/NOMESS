package writer

import (
	"context"
	"encoding/json"
	"sort"

	"lyra/internal/catalog"
)

// recordDecisions writes the per-field pending ledger. verifyState is one of
// verified/rolled_back/restore_failed/external_conflict. On success the caller
// updates tags and the track facts only after these rows exist.
func (w *Writer) recordDecisions(ctx context.Context, req Request, ops []*fileOp, verifyState, detail string, success bool) ([]int64, error) {
	now := w.now().UnixNano()
	var batch []catalog.Decision
	for _, op := range ops {
		provider := req.Provider
		candidateID := req.CandidateID
		ruleSHA := req.RuleSHA
		switch op.kind {
		case "cover":
			if req.CoverProvider != "" {
				provider = req.CoverProvider
			}
			if req.CoverCandidateID != 0 {
				candidateID = req.CoverCandidateID
			}
			if req.CoverRuleSHA != "" {
				ruleSHA = req.CoverRuleSHA
			}
		case "lyrics":
			if req.LyricsProvider != "" {
				provider = req.LyricsProvider
			}
			if req.LyricsCandidateID != 0 {
				candidateID = req.LyricsCandidateID
			}
			if req.LyricsRuleSHA != "" {
				ruleSHA = req.LyricsRuleSHA
			}
		}
		if provider == "" {
			provider = "manual"
		}
		man := op.backupManifest
		man.TrackID = req.TrackID
		if man.Kind == "" {
			man.Kind = op.kind
		}
		man.Target = op.target
		man.Backup = op.backup
		man.OriginalAbsent = !op.original
		man.OldSHA256 = op.oldSHA
		man.NewSHA256 = op.newSHA
		man.AudioHashBefore = op.audioHashBefore
		man.AudioHashAfter = op.audioAfter
		man.Mode = uint32(op.mode.Perm())
		ref, err := json.Marshal(man)
		if err != nil {
			return nil, err
		}
		switch op.kind {
		case "tag":
			fields := make([]string, 0, len(op.changes))
			for f := range op.changes {
				fields = append(fields, f)
			}
			sort.Strings(fields)
			for _, field := range fields {
				batch = append(batch, catalog.Decision{
					TrackID: req.TrackID, Action: "tag", Field: field,
					OldValue: decisionValue(field, op.before.values(field)),
					NewValue: decisionValue(field, op.changes[field]), OldSource: op.oldSources[field],
					Provider: provider, CandidateID: candidateID, RuleSHA: ruleSHA,
					AppliedNS: now, VerifyState: verifyState, VerifyDetail: detail,
					BackupRef: string(ref), RunID: req.RunID,
				})
			}
			if op.embed.cover != nil {
				cprovider, ccandidate, crule := req.CoverProvider, req.CoverCandidateID, req.CoverRuleSHA
				if cprovider == "" {
					cprovider = provider
				}
				if ccandidate == 0 {
					ccandidate = candidateID
				}
				if crule == "" {
					crule = ruleSHA
				}
				batch = append(batch, catalog.Decision{
					TrackID: req.TrackID, Action: "cover", Field: "cover",
					OldValue: op.before.CoverHash, NewValue: sha256Hex(op.embed.cover),
					Provider: cprovider, CandidateID: ccandidate, RuleSHA: crule,
					AppliedNS: now, VerifyState: verifyState, VerifyDetail: detail,
					BackupRef: string(ref), RunID: req.RunID,
				})
			}
			if op.embed.lyricsSet {
				lprovider, lcandidate, lrule := req.LyricsProvider, req.LyricsCandidateID, req.LyricsRuleSHA
				if lprovider == "" {
					lprovider = provider
				}
				if lcandidate == 0 {
					lcandidate = candidateID
				}
				if lrule == "" {
					lrule = ruleSHA
				}
				batch = append(batch, catalog.Decision{
					TrackID: req.TrackID, Action: "lyrics", Field: "lyrics",
					OldValue: op.before.Lyrics, NewValue: op.embed.lyrics,
					Provider: lprovider, CandidateID: lcandidate, RuleSHA: lrule,
					AppliedNS: now, VerifyState: verifyState, VerifyDetail: detail,
					BackupRef: string(ref), RunID: req.RunID,
				})
			}
		case "cover", "lyrics":
			oldv := op.oldSHA
			if !op.original {
				oldv = ""
			}
			batch = append(batch, catalog.Decision{
				TrackID: req.TrackID, Action: op.kind, Field: op.kind,
				OldValue: oldv, NewValue: op.newSHA, Provider: provider,
				CandidateID: candidateID, RuleSHA: ruleSHA, AppliedNS: now,
				VerifyState: verifyState, VerifyDetail: detail, BackupRef: string(ref), RunID: req.RunID,
			})
		}
	}
	return w.Store.InsertDecisions(ctx, batch)
}
