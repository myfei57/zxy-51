package cleanup

import (
	"time"
)

func (s *RecordStore) Apply(rec Record, soiling SoilingSource) error {
	return s.Add(rec)
}

func (s *RecordStore) NewRecord(arrayID, stringID string, waterCost float64) Record {
	return Record{
		ArrayID:         arrayID,
		StringID:        stringID,
		WashedAt:        time.Now().UTC(),
		PostWashSoiling: 0,
		WaterCost:       waterCost,
	}
}
