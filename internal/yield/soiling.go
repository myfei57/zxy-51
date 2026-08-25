package yield

import (
	"fmt"

	"pvstation/internal/store"
)

type Soiling struct {
	fs *store.FileStore
}

func NewSoiling(fs *store.FileStore) *Soiling {
	return &Soiling{fs: fs}
}

func (s *Soiling) Read(stringID string) (float64, error) {
	var ratio float64
	if err := s.fs.ReadJSON("yield/soiling/"+stringID+".json", &ratio); err != nil {
		return 0, fmt.Errorf("soiling for %s: %w", stringID, err)
	}
	return ratio, nil
}

func (s *Soiling) Write(stringID string, ratio float64) error {
	if ratio < 0 || ratio > 1 {
		return fmt.Errorf("soiling ratio must be between 0 and 1")
	}
	return s.fs.WriteJSON("yield/soiling/"+stringID+".json", ratio)
}

func (s *Soiling) Record(stringID string, ratio float64) error {
	return s.Write(stringID, ratio)
}

func (s *Soiling) Reset(stringID string) error {
	return s.Write(stringID, 0)
}
