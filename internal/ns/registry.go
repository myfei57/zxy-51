package ns

import (
	"pvstation/internal/store"
)

type Registry struct {
	idx *store.Index
}

func NewRegistry(fs *store.FileStore) *Registry {
	idx := store.NewIndex(fs, "ns/registry")
	return &Registry{idx: idx}
}

func (r *Registry) Register(rowID, nsID string) error {
	return r.idx.Set(rowID, nsID)
}

func (r *Registry) Lookup(rowID string) (string, error) {
	return r.idx.Get(rowID)
}

func (r *Registry) Unregister(rowID string) error {
	return r.idx.Delete(rowID)
}

func (r *Registry) RowsIn(nsID string) ([]store.KV, error) {
	rows, err := r.idx.List()
	if err != nil {
		return nil, err
	}
	kept := rows[:0]
	for _, row := range rows {
		if row.Value == nsID {
			kept = append(kept, row)
		}
	}
	return kept, nil
}
