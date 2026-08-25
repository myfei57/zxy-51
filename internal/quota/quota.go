package quota

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Quota struct {
	ID           string
	ArrayID      string
	Month        string
	AllocatedKWh float64
	UsedKWh      float64
	CreatedAt    time.Time
}

type Manager struct {
	fs *store.FileStore
}

func NewManager(fs *store.FileStore) *Manager {
	return &Manager{fs: fs}
}

func (m *Manager) Allocate(arrayID, month string, kwh float64) (Quota, error) {
	if arrayID == "" || month == "" || kwh <= 0 {
		return Quota{}, fmt.Errorf("quota needs an array, a month and a positive amount")
	}
	existing, err := m.Get(arrayID, month)
	if err != nil {
		existing = Quota{ID: arrayID + "-" + month, ArrayID: arrayID, Month: month, CreatedAt: time.Now().UTC()}
	}
	existing.AllocatedKWh = kwh
	return existing, m.fs.WriteJSON("quota/"+arrayID+"/"+month+".json", existing)
}

func (m *Manager) Get(arrayID, month string) (Quota, error) {
	var item Quota
	if err := m.fs.ReadJSON("quota/"+arrayID+"/"+month+".json", &item); err != nil {
		return Quota{}, fmt.Errorf("quota %s/%s: %w", arrayID, month, err)
	}
	return item, nil
}

func (m *Manager) Use(arrayID, month string, kwh float64) (Quota, error) {
	item, err := m.Get(arrayID, month)
	if err != nil {
		return Quota{}, err
	}
	item.UsedKWh += kwh
	return item, m.Save(item)
}

func (m *Manager) Save(item Quota) error {
	item.CreatedAt = time.Now().UTC()
	return m.fs.WriteJSON("quota/"+item.ArrayID+"/"+item.Month+".json", item)
}

func (m *Manager) List(arrayID string) ([]Quota, error) {
	months, err := m.fs.List("quota/" + arrayID)
	if err != nil {
		return nil, err
	}
	items := make([]Quota, 0, len(months))
	for _, month := range months {
		item, err := m.Get(arrayID, month)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
