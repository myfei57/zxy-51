package array

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Array struct {
	ID          string
	NamespaceID string
	Name        string
	RowSpacing  float64
	PanelCount  int
	CreatedAt   time.Time
}

type Manager struct {
	fs *store.FileStore
}

func NewManager(fs *store.FileStore) *Manager {
	return &Manager{fs: fs}
}

func (m *Manager) Create(id, nsID, name string, spacing float64, panels int) (Array, error) {
	if id == "" || nsID == "" || name == "" {
		return Array{}, fmt.Errorf("array id, namespace and name are required")
	}
	item := Array{
		ID:          id,
		NamespaceID: nsID,
		Name:        name,
		RowSpacing:  spacing,
		PanelCount:  panels,
		CreatedAt:   time.Now().UTC(),
	}
	if err := m.fs.WriteJSON("arrays/"+id+"/array.json", item); err != nil {
		return Array{}, err
	}
	return item, nil
}

func (m *Manager) Get(id string) (Array, error) {
	var item Array
	if err := m.fs.ReadJSON("arrays/"+id+"/array.json", &item); err != nil {
		return Array{}, fmt.Errorf("array %s: %w", id, err)
	}
	return item, nil
}

func (m *Manager) List(nsID string) ([]Array, error) {
	ids, err := m.fs.ListDirs("arrays")
	if err != nil {
		return nil, err
	}
	items := make([]Array, 0, len(ids))
	for _, id := range ids {
		item, err := m.Get(id)
		if err != nil {
			return nil, err
		}
		if nsID == "" || item.NamespaceID == nsID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (m *Manager) Save(item Array) error {
	return m.fs.WriteJSON("arrays/"+item.ID+"/array.json", item)
}

func (m *Manager) Remove(id string) error {
	return m.fs.Remove("arrays/" + id + "/array.json")
}
