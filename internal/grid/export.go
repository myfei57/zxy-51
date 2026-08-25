package grid

import (
	"time"

	"pvstation/internal/store"
)

type ExportRecord struct {
	InverterID string
	Power      float64
	Limit      float64
	At         time.Time
}

type Export struct {
	fs       *store.FileStore
	limiter  *Limiter
	snapshot *store.Snapshot
}

func NewExport(fs *store.FileStore, limiter *Limiter, snapshot *store.Snapshot) *Export {
	return &Export{fs: fs, limiter: limiter, snapshot: snapshot}
}

func (e *Export) Record(invID string, power float64) (ExportRecord, error) {
	limit, err := e.limiter.CurrentLimit(invID)
	if err != nil {
		return ExportRecord{}, err
	}
	record := ExportRecord{InverterID: invID, Power: power, Limit: limit, At: time.Now().UTC()}
	if err := e.fs.AppendJSONL("grid/exports/"+invID+".jsonl", record); err != nil {
		return ExportRecord{}, err
	}
	if err := e.snapshot.Save("export-"+invID, record); err != nil {
		return ExportRecord{}, err
	}
	return record, nil
}

func (e *Export) Recent(invID string, limit int) ([]ExportRecord, error) {
	rows, err := e.fs.ReadJSONL("grid/exports/" + invID + ".jsonl")
	if err != nil {
		return nil, err
	}
	records := make([]ExportRecord, 0, len(rows))
	for _, row := range rows {
		at, _ := row["At"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		records = append(records, ExportRecord{
			InverterID: toString(row["InverterID"]),
			Power:      toFloat(row["Power"]),
			Limit:      toFloat(row["Limit"]),
			At:         parsed,
		})
	}
	if limit > 0 && len(records) > limit {
		records = records[len(records)-limit:]
	}
	return records, nil
}

func toString(v any) string {
	text, _ := v.(string)
	return text
}

func toFloat(v any) float64 {
	value, _ := v.(float64)
	return value
}
