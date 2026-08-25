package array

import (
	"fmt"

	"pvstation/internal/store"
)

type Wiring struct {
	fs *store.FileStore
}

func NewWiring(fs *store.FileStore) *Wiring {
	return &Wiring{fs: fs}
}

func (w *Wiring) Rewire(arrayID string, port int, stringID string) error {
	mapping, err := w.snapshot(arrayID)
	if err != nil {
		return err
	}
	mapping[port] = stringID
	return w.fs.WriteJSON("arrays/"+arrayID+"/mapping.json", mapping)
}

func (w *Wiring) SnapshotMapping(arrayID string) (map[int]string, error) {
	return w.snapshot(arrayID)
}

func (w *Wiring) snapshot(arrayID string) (map[int]string, error) {
	var mapping map[int]string
	if err := w.fs.ReadJSON("arrays/"+arrayID+"/mapping.json", &mapping); err != nil {
		mapping = make(map[int]string)
	}
	if mapping == nil {
		return nil, fmt.Errorf("array %s has no mapping", arrayID)
	}
	return mapping, nil
}
