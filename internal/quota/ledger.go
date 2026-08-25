package quota

import (
	"time"

	"pvstation/internal/store"
)

type Ledger struct {
	fs       *store.FileStore
	manager  *Manager
	snapshot *store.Snapshot
}

func NewLedger(fs *store.FileStore, manager *Manager, snapshot *store.Snapshot) *Ledger {
	return &Ledger{fs: fs, manager: manager, snapshot: snapshot}
}

func (l *Ledger) Post(arrayID, month string, delta float64) (Quota, error) {
	item, err := l.manager.Get(arrayID, month)
	if err != nil {
		return Quota{}, err
	}
	item.UsedKWh += delta
	if err := l.manager.Save(item); err != nil {
		return Quota{}, err
	}
	if err := l.fs.AppendJSONL("quota/"+arrayID+"/ledger.jsonl", map[string]any{
		"ArrayID": arrayID,
		"Month":   month,
		"Delta":   delta,
		"At":      time.Now().UTC(),
	}); err != nil {
		return Quota{}, err
	}
	if err := l.snapshot.Save("quota-"+arrayID+"-"+month, item); err != nil {
		return Quota{}, err
	}
	return item, nil
}

func (l *Ledger) Balance(arrayID, month string) (float64, error) {
	item, err := l.manager.Get(arrayID, month)
	if err != nil {
		return 0, err
	}
	return item.AllocatedKWh - item.UsedKWh, nil
}
