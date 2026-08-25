package irrad

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Reading struct {
	ID         string
	ArrayID    string
	Irradiance float64
	Seq        int
	At         time.Time
}

type Store struct {
	fs *store.FileStore
}

func NewStore(fs *store.FileStore) *Store {
	return &Store{fs: fs}
}

func (s *Store) Save(reading Reading) (Reading, error) {
	if reading.ArrayID == "" {
		return Reading{}, fmt.Errorf("array id is required")
	}
	last, err := s.Last(reading.ArrayID)
	if err != nil {
		return Reading{}, err
	}
	reading.Seq = last.Seq + 1
	reading.ID = fmt.Sprintf("irr-%s-%d", reading.ArrayID, reading.Seq)
	reading.At = time.Now().UTC()
	if err := s.fs.AppendJSONL("irrad/"+reading.ArrayID+"/readings.jsonl", reading); err != nil {
		return Reading{}, err
	}
	return reading, nil
}

func (s *Store) Last(arrayID string) (Reading, error) {
	readings, err := s.List(arrayID, 1)
	if err != nil {
		return Reading{}, err
	}
	if len(readings) == 0 {
		return Reading{}, nil
	}
	return readings[len(readings)-1], nil
}

func (s *Store) List(arrayID string, limit int) ([]Reading, error) {
	rows, err := s.fs.ReadJSONL("irrad/" + arrayID + "/readings.jsonl")
	if err != nil {
		return nil, err
	}
	readings := make([]Reading, 0, len(rows))
	for _, row := range rows {
		at, _ := row["At"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		readings = append(readings, Reading{
			ID:         toString(row["ID"]),
			ArrayID:    toString(row["ArrayID"]),
			Irradiance: toFloat(row["Irradiance"]),
			Seq:        toInt(row["Seq"]),
			At:         parsed,
		})
	}
	if limit > 0 && len(readings) > limit {
		readings = readings[len(readings)-limit:]
	}
	return readings, nil
}

func toString(v any) string {
	text, _ := v.(string)
	return text
}

func toFloat(v any) float64 {
	value, _ := v.(float64)
	return value
}

func toInt(v any) int {
	value, _ := v.(float64)
	return int(value)
}
