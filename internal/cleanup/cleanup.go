package cleanup

import (
	"fmt"
	"time"

	"pvstation/internal/store"
	"pvstation/internal/yield"
)

type Record struct {
	ID              string
	ArrayID         string
	StringID        string
	WashedAt        time.Time
	PostWashSoiling float64
	WaterCost       float64
}

type RecordStore struct {
	fs *store.FileStore
}

func NewRecordStore(fs *store.FileStore) *RecordStore {
	return &RecordStore{fs: fs}
}

func (s *RecordStore) Add(rec Record) error {
	if rec.StringID == "" || rec.ArrayID == "" {
		return fmt.Errorf("record needs an array and a string")
	}
	rec.ID = rec.StringID + "-" + rec.WashedAt.UTC().Format("20060102150405")
	return s.fs.AppendJSONL("cleanup/"+rec.ArrayID+"/records.jsonl", rec)
}

func (s *RecordStore) List(arrayID string) ([]Record, error) {
	rows, err := s.fs.ReadJSONL("cleanup/" + arrayID + "/records.jsonl")
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(rows))
	for _, row := range rows {
		at, _ := row["WashedAt"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		records = append(records, Record{
			ID:              toString(row["ID"]),
			ArrayID:         toString(row["ArrayID"]),
			StringID:        toString(row["StringID"]),
			WashedAt:        parsed,
			PostWashSoiling: toFloat(row["PostWashSoiling"]),
			WaterCost:       toFloat(row["WaterCost"]),
		})
	}
	return records, nil
}

func (s *RecordStore) ForDate(arrayID, date string) ([]Record, error) {
	records, err := s.List(arrayID)
	if err != nil {
		return nil, err
	}
	kept := records[:0]
	for _, rec := range records {
		if rec.WashedAt.UTC().Format("2006-01-02") == date {
			kept = append(kept, rec)
		}
	}
	return kept, nil
}

func (s *RecordStore) RecordsForDay(arrayID, date string) ([]yield.RecordView, error) {
	records, err := s.ForDate(arrayID, date)
	if err != nil {
		return nil, err
	}
	views := make([]yield.RecordView, 0, len(records))
	for _, rec := range records {
		views = append(views, yield.RecordView{
			StringID:        rec.StringID,
			PostWashSoiling: rec.PostWashSoiling,
		})
	}
	return views, nil
}

func toString(v any) string {
	text, _ := v.(string)
	return text
}

func toFloat(v any) float64 {
	value, _ := v.(float64)
	return value
}
