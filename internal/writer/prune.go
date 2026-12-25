package writer

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"time"
)

// PruneBackups enforces backup_keep_days and backup_max_gb for successful
// writes. It never deletes backups attached to rolled_back/restore_failed/
// external_conflict decisions, or to pending restore_failed/external_conflict
// intents: those scenes are preserved for manual inspection.
func (w *Writer) PruneBackups(ctx context.Context) ([]string, error) {
	rows, err := w.Store.BackupRefs(ctx)
	if err != nil {
		return nil, err
	}
	protected, err := w.Store.ProtectedBackups(ctx)
	if err != nil {
		return nil, err
	}
	type entry struct {
		applied int64
		path    string
	}
	unique := map[string]entry{}
	keepForever := map[string]bool{}
	for _, r := range rows {
		var man backupManifest
		if json.Unmarshal([]byte(r.BackupRef), &man) != nil || man.Backup == "" {
			continue
		}
		if r.VerifyState != "verified" {
			// Failed/rollback/conflict scenes stay until a human resolves them.
			keepForever[man.Backup] = true
			continue
		}
		e, ok := unique[man.Backup]
		if !ok || r.AppliedNS > e.applied {
			unique[man.Backup] = entry{applied: r.AppliedNS, path: man.Backup}
		}
	}
	nowNS := w.now().UnixNano()
	keepNS := int64(0)
	if w.Config.BackupKeepDays > 0 {
		keepNS = int64(w.Config.BackupKeepDays) * 24 * int64(time.Hour)
	}
	var candidates []entry
	var removed []string
	for p, e := range unique {
		if keepForever[p] || protected[p] {
			continue
		}
		info, err := os.Stat(p)
		if err != nil || info.IsDir() {
			continue
		}
		if keepNS > 0 && nowNS-e.applied > keepNS {
			if os.Remove(p) == nil {
				removed = append(removed, p)
			}
			continue
		}
		// A zero keep-days means "prune immediately" for expired success backups.
		if w.Config.BackupKeepDays == 0 && nowNS-e.applied > 0 {
			if os.Remove(p) == nil {
				removed = append(removed, p)
			}
			continue
		}
		candidates = append(candidates, e)
	}
	maxBytes := int64(w.Config.BackupMaxGB) * (1 << 30)
	if maxBytes > 0 {
		var total int64
		for _, e := range candidates {
			if info, err := os.Stat(e.path); err == nil {
				total += info.Size()
			}
		}
		sort.Slice(candidates, func(i, j int) bool { return candidates[i].applied < candidates[j].applied })
		for _, e := range candidates {
			if total <= maxBytes {
				break
			}
			if info, err := os.Stat(e.path); err == nil {
				total -= info.Size()
				if os.Remove(e.path) == nil {
					removed = append(removed, e.path)
				}
			}
		}
	}
	return removed, nil
}
