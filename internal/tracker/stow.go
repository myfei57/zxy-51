package tracker

import (
	"time"

	"pvstation/internal/ns"
	"pvstation/internal/store"
)

type stowPlan struct {
	NamespaceID string
	WindDir     string
	TrackerIDs  []string
	At          time.Time
}

type Stower struct {
	store *Store
	rows  *ns.RowStore
	fs    *store.FileStore
}

func NewStower(store *Store, rows *ns.RowStore, fs *store.FileStore) *Stower {
	return &Stower{store: store, rows: rows, fs: fs}
}

func (s *Stower) Stow(nsID, windDir string) ([]string, error) {
	if err := s.rows.RefreshWind(nsID, windDir); err != nil {
		return nil, err
	}
	ordered, err := s.rows.OrderForWind(nsID)
	if err != nil {
		return nil, err
	}
	locked := make([]string, 0)
	for _, row := range ordered {
		trackers, err := s.store.ListByRow(row.ID)
		if err != nil {
			return nil, err
		}
		for _, item := range trackers {
			item.Locked = true
			item.Angle = 0
			item.UpdatedAt = time.Now().UTC()
			if err := s.store.Save(item); err != nil {
				return nil, err
			}
			locked = append(locked, item.ID)
		}
	}
	plan := stowPlan{NamespaceID: nsID, WindDir: windDir, TrackerIDs: locked, At: time.Now().UTC()}
	if err := s.fs.AppendJSONL("stow/"+nsID+"/plans.jsonl", plan); err != nil {
		return nil, err
	}
	return locked, nil
}
