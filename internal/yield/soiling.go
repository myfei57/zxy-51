package yield

import (
	"fmt"

	"pvstation/internal/store"
)

type Soiling struct {
	fs    *store.FileStore
	cache map[string]float64
}

func NewSoiling(fs *store.FileStore) *Soiling {
	return &Soiling{fs: fs, cache: make(map[string]float64)}
}

func (s *Soiling) Read(stringID string) (float64, error) {
	if ratio, ok := s.cache[stringID]; ok {
		return ratio, nil
	}
	if err := s.warmCache(stringID); err != nil {
		return 0, err
	}
	if ratio, ok := s.cache[stringID]; ok {
		return ratio, nil
	}
	return 0, fmt.Errorf("soiling for %s: not cached", stringID)
}

func (s *Soiling) warmCache(stringID string) error {
	var ratio float64
	if err := s.fs.ReadJSON("yield/soiling/"+stringID+".json", &ratio); err != nil {
		return fmt.Errorf("soiling for %s: %w", stringID, err)
	}
	s.cache[stringID] = ratio
	return nil
}

func (s *Soiling) Write(stringID string, ratio float64) error {
	if ratio < 0 || ratio > 1 {
		return fmt.Errorf("soiling ratio must be between 0 and 1")
	}
	if err := s.fs.WriteJSON("yield/soiling/"+stringID+".json", ratio); err != nil {
		return err
	}
	// Keep the in-memory cache in sync with disk so later reads reflect the
	// latest value (e.g. after a wash resets soiling to 0) instead of a stale
	// pre-write reading.
	s.cache[stringID] = ratio
	return nil
}

func (s *Soiling) Record(stringID string, ratio float64) error {
	return s.Write(stringID, ratio)
}

func (s *Soiling) Reset(stringID string) error {
	return s.Write(stringID, 0)
}
