package tracker

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Tracker struct {
	ID        string
	ArrayID   string
	RowID     string
	Name      string
	Angle     float64
	BaseAngle float64
	Locked    bool
	UpdatedAt time.Time
}

type Store struct {
	fs *store.FileStore
}

func NewStore(fs *store.FileStore) *Store {
	return &Store{fs: fs}
}

func (s *Store) Add(item Tracker) error {
	if item.ID == "" || item.ArrayID == "" {
		return fmt.Errorf("tracker id and array are required")
	}
	item.UpdatedAt = time.Now().UTC()
	return s.fs.WriteJSON("trackers/"+item.ID+"/tracker.json", item)
}

func (s *Store) Get(id string) (Tracker, error) {
	var item Tracker
	if err := s.fs.ReadJSON("trackers/"+id+"/tracker.json", &item); err != nil {
		return Tracker{}, fmt.Errorf("tracker %s: %w", id, err)
	}
	return item, nil
}

func (s *Store) Save(item Tracker) error {
	item.UpdatedAt = time.Now().UTC()
	return s.fs.WriteJSON("trackers/"+item.ID+"/tracker.json", item)
}

func (s *Store) List(arrayID string) ([]Tracker, error) {
	ids, err := s.fs.ListDirs("trackers")
	if err != nil {
		return nil, err
	}
	items := make([]Tracker, 0, len(ids))
	for _, id := range ids {
		if id == "shadow" {
			continue
		}
		item, err := s.Get(id)
		if err != nil {
			return nil, err
		}
		if arrayID == "" || item.ArrayID == arrayID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *Store) ListByRow(rowID string) ([]Tracker, error) {
	items, err := s.List("")
	if err != nil {
		return nil, err
	}
	kept := items[:0]
	for _, item := range items {
		if item.RowID == rowID {
			kept = append(kept, item)
		}
	}
	return kept, nil
}

func (s *Store) SetBaseAngle(id string, angle float64) (Tracker, error) {
	item, err := s.Get(id)
	if err != nil {
		return Tracker{}, err
	}
	item.BaseAngle = angle
	if err := s.Save(item); err != nil {
		return Tracker{}, err
	}
	return item, nil
}
