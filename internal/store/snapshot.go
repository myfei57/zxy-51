package store

import (
	"fmt"
)

type Snapshot struct {
	fs    *FileStore
	scope string
}

func NewSnapshot(fs *FileStore, scope string) *Snapshot {
	return &Snapshot{fs: fs, scope: scope}
}

func (s *Snapshot) Save(name string, v any) error {
	return s.fs.WriteJSON(fmt.Sprintf("snapshots/%s-%s.json", s.scope, name), v)
}
