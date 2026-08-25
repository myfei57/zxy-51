package temp

import (
	"sort"
	"time"

	"pvstation/internal/store"
)

type Reading struct {
	ID      string
	PanelID string
	Celsius float64
	At      time.Time
}

type Store struct {
	fs *store.FileStore
}

func NewStore(fs *store.FileStore) *Store {
	return &Store{fs: fs}
}

func (s *Store) Add(reading Reading) error {
	if reading.PanelID == "" {
		return errEmptyPanel
	}
	reading.ID = reading.PanelID + "-" + reading.At.UTC().Format("20060102150405")
	reading.At = reading.At.UTC()
	return s.fs.AppendJSONL("temp/"+reading.PanelID+"/readings.jsonl", reading)
}

func (s *Store) Last(panelID string) (Reading, error) {
	readings, err := s.Since(panelID, 24*60)
	if err != nil {
		return Reading{}, err
	}
	if len(readings) == 0 {
		return Reading{}, errNoReading
	}
	return readings[len(readings)-1], nil
}

func (s *Store) Since(panelID string, windowMinutes int) ([]Reading, error) {
	rows, err := s.fs.ReadJSONL("temp/" + panelID + "/readings.jsonl")
	if err != nil {
		return nil, err
	}
	cutoff := time.Now().UTC().Add(-time.Duration(windowMinutes) * time.Minute)
	readings := make([]Reading, 0, len(rows))
	for _, row := range rows {
		at, ok := row["At"].(string)
		if !ok {
			continue
		}
		parsed, err := time.Parse(time.RFC3339, at)
		if err != nil {
			continue
		}
		readings = append(readings, Reading{
			ID:      asString(row["ID"]),
			PanelID: asString(row["PanelID"]),
			Celsius: asFloat(row["Celsius"]),
			At:      parsed,
		})
	}
	sort.Slice(readings, func(i, j int) bool { return readings[i].At.Before(readings[j].At) })
	kept := readings[:0]
	for _, reading := range readings {
		if !reading.At.Before(cutoff) {
			kept = append(kept, reading)
		}
	}
	return kept, nil
}

func asString(v any) string {
	text, _ := v.(string)
	return text
}

func asFloat(v any) float64 {
	value, _ := v.(float64)
	return value
}
