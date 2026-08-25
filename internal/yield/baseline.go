package yield

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

const (
	derateFactor = 0.85
	sunHours     = 5.0
)

type baselineRecord struct {
	StringID  string
	Rating    float64
	KWhPerDay float64
	UpdatedAt time.Time
}

type Baseline struct {
	fs          *store.FileStore
	cacheKWh    map[string]float64
	cacheRating map[string]float64
}

func NewBaseline(fs *store.FileStore) *Baseline {
	return &Baseline{fs: fs, cacheKWh: make(map[string]float64), cacheRating: make(map[string]float64)}
}

func (b *Baseline) Refresh(stringID string, rating float64) error {
	if stringID == "" || rating <= 0 {
		return fmt.Errorf("baseline needs a string id and a positive rating")
	}
	record := baselineRecord{
		StringID:  stringID,
		Rating:    rating,
		KWhPerDay: rating * derateFactor * sunHours / 1000,
		UpdatedAt: time.Now().UTC(),
	}
	if err := b.fs.WriteJSON("yield/baselines/"+stringID+".json", record); err != nil {
		return err
	}
	// Update the in-memory cache so Get/rating serve the new value immediately,
	// otherwise yield accounting keeps judging against the stale pre-replacement
	// expected generation.
	b.cacheKWh[stringID] = record.KWhPerDay
	b.cacheRating[stringID] = record.Rating
	return nil
}

func (b *Baseline) Get(stringID string) (float64, error) {
	if value, ok := b.cacheKWh[stringID]; ok {
		return value, nil
	}
	record, err := b.loadRecord(stringID)
	if err != nil {
		return 0, err
	}
	b.cacheKWh[stringID] = record.KWhPerDay
	return record.KWhPerDay, nil
}

func (b *Baseline) loadRecord(stringID string) (baselineRecord, error) {
	var record baselineRecord
	if err := b.fs.ReadJSON("yield/baselines/"+stringID+".json", &record); err != nil {
		return baselineRecord{}, fmt.Errorf("baseline for %s: %w", stringID, err)
	}
	return record, nil
}

func (b *Baseline) rating(stringID string) (float64, error) {
	if value, ok := b.cacheRating[stringID]; ok {
		return value, nil
	}
	var record baselineRecord
	if err := b.fs.ReadJSON("yield/baselines/"+stringID+".json", &record); err != nil {
		return 0, fmt.Errorf("baseline for %s: %w", stringID, err)
	}
	b.cacheRating[stringID] = record.Rating
	return record.Rating, nil
}
