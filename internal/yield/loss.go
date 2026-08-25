package yield

import (
	"time"

	"pvstation/internal/store"
)

type RecordView struct {
	StringID        string
	PostWashSoiling float64
}

type RecordSource interface {
	RecordsForDay(arrayID, date string) ([]RecordView, error)
}

type Loss struct {
	fs      *store.FileStore
	soiling *Soiling
	records RecordSource
}

func NewLoss(fs *store.FileStore, soiling *Soiling, records RecordSource) *Loss {
	return &Loss{fs: fs, soiling: soiling, records: records}
}

func (l *Loss) ComputeDay(arrayID, stringID, date string, expectedKWh float64) (float64, error) {
	ratio, err := l.soiling.Read(stringID)
	if err != nil {
		return 0, err
	}
	loss := expectedKWh * ratio
	if err := l.fs.AppendJSONL("yield/"+arrayID+"/losses.jsonl", map[string]any{
		"StringID": stringID,
		"Date":     date,
		"LossKWh":  loss,
		"At":       time.Now().UTC(),
	}); err != nil {
		return 0, err
	}
	views, err := l.records.RecordsForDay(arrayID, date)
	if err != nil {
		return 0, err
	}
	for _, view := range views {
		if err := l.soiling.Write(view.StringID, view.PostWashSoiling); err != nil {
			return 0, err
		}
	}
	return loss, nil
}

func (l *Loss) Report(arrayID, date string) (map[string]float64, error) {
	views, err := l.records.RecordsForDay(arrayID, date)
	if err != nil {
		return nil, err
	}
	report := make(map[string]float64)
	for _, view := range views {
		ratio, err := l.soiling.Read(view.StringID)
		if err != nil {
			continue
		}
		report[view.StringID] = ratio
	}
	return report, nil
}
