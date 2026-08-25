package store

import (
	"fmt"
)

type KV struct {
	Key   string
	Value string
}

type Index struct {
	fs      *FileStore
	scope   string
	entries map[string]string
}

func NewIndex(fs *FileStore, scope string) *Index {
	idx := &Index{fs: fs, scope: scope, entries: make(map[string]string)}
	var rows []KV
	if err := fs.ReadJSON(scope+"/index.json", &rows); err != nil {
		return idx
	}
	for _, row := range rows {
		idx.entries[row.Key] = row.Value
	}
	return idx
}

func (x *Index) Set(name, id string) error {
	x.entries[name] = id
	return x.persist()
}

func (x *Index) Get(name string) (string, error) {
	id, ok := x.entries[name]
	if !ok {
		return "", fmt.Errorf("index %s: key %q not found", x.scope, name)
	}
	return id, nil
}

func (x *Index) Delete(name string) error {
	delete(x.entries, name)
	return x.persist()
}

func (x *Index) List() ([]KV, error) {
	rows := make([]KV, 0, len(x.entries))
	for key, value := range x.entries {
		rows = append(rows, KV{Key: key, Value: value})
	}
	return rows, nil
}

func (x *Index) persist() error {
	rows := make([]KV, 0, len(x.entries))
	for key, value := range x.entries {
		rows = append(rows, KV{Key: key, Value: value})
	}
	return x.fs.WriteJSON(x.scope+"/index.json", rows)
}
