package ns

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Namespace struct {
	ID        string
	Name      string
	Site      string
	CreatedAt time.Time
}

type Manager struct {
	fs *store.FileStore
}

func NewManager(fs *store.FileStore) *Manager {
	return &Manager{fs: fs}
}

func (m *Manager) Create(id, name, site string) (Namespace, error) {
	if id == "" || name == "" {
		return Namespace{}, fmt.Errorf("namespace id and name are required")
	}
	item := Namespace{ID: id, Name: name, Site: site, CreatedAt: time.Now().UTC()}
	if err := m.fs.WriteJSON("ns/"+id+"/namespace.json", item); err != nil {
		return Namespace{}, err
	}
	return item, nil
}

func (m *Manager) Get(id string) (Namespace, error) {
	var item Namespace
	if err := m.fs.ReadJSON("ns/"+id+"/namespace.json", &item); err != nil {
		return Namespace{}, fmt.Errorf("namespace %s: %w", id, err)
	}
	return item, nil
}

func (m *Manager) List() ([]Namespace, error) {
	ids, err := m.fs.ListDirs("ns")
	if err != nil {
		return nil, err
	}
	items := make([]Namespace, 0, len(ids))
	for _, id := range ids {
		if id == "registry" {
			continue
		}
		item, err := m.Get(id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (m *Manager) Remove(id string) error {
	if !m.fs.Exists("ns/" + id + "/namespace.json") {
		return fmt.Errorf("namespace %s not found", id)
	}
	if err := m.fs.Remove("ns/" + id + "/namespace.json"); err != nil {
		return err
	}
	return m.fs.Remove("ns/" + id + "/rows.json")
}
