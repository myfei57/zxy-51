package inverter

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Inverter struct {
	ID           string
	ArrayID      string
	Name         string
	Band         string
	BandSeq      int
	CurrentLimit float64
	OutputPower  float64
	ColdStart    bool
	UpdatedAt    time.Time
}

type Store struct {
	fs *store.FileStore
}

func NewStore(fs *store.FileStore) *Store {
	return &Store{fs: fs}
}

func (s *Store) Add(item Inverter) error {
	if item.ID == "" || item.ArrayID == "" {
		return fmt.Errorf("inverter id and array are required")
	}
	item.UpdatedAt = time.Now().UTC()
	return s.fs.WriteJSON("inverters/"+item.ID+"/inverter.json", item)
}

func (s *Store) Get(id string) (Inverter, error) {
	var item Inverter
	if err := s.fs.ReadJSON("inverters/"+id+"/inverter.json", &item); err != nil {
		return Inverter{}, fmt.Errorf("inverter %s: %w", id, err)
	}
	return item, nil
}

func (s *Store) Save(item Inverter) error {
	item.UpdatedAt = time.Now().UTC()
	return s.fs.WriteJSON("inverters/"+item.ID+"/inverter.json", item)
}

func (s *Store) List(arrayID string) ([]Inverter, error) {
	ids, err := s.fs.ListDirs("inverters")
	if err != nil {
		return nil, err
	}
	items := make([]Inverter, 0, len(ids))
	for _, id := range ids {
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
