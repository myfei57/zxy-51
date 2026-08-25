package cleanup

import (
	"time"
)

func (s *RecordStore) Apply(rec Record, soiling SoilingSource) error {
	if err := s.Add(rec); err != nil {
		return err
	}
	return soiling.Write(rec.StringID, rec.PostWashSoiling)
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
