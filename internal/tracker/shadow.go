package tracker

import (
	"fmt"
	"math"

	"pvstation/internal/store"
)

type shadowBaseline struct {
	ArrayID   string
	Spacing   float64
	StopAngle float64
}

type Shadow struct {
	fs *store.FileStore
}

func NewShadow(fs *store.FileStore) *Shadow {
	return &Shadow{fs: fs}
}

func (s *Shadow) RefreshBaseline(arrayID string, spacing float64) error {
	baseline, err := s.current(arrayID)
	if err != nil {
		baseline = shadowBaseline{ArrayID: arrayID, Spacing: spacing, StopAngle: stopAngleFor(spacing)}
	}
	baseline.ArrayID = arrayID
	return s.retain(arrayID, baseline)
}

func (s *Shadow) retain(arrayID string, baseline shadowBaseline) error {
	return s.fs.WriteJSON("trackers/shadow/"+arrayID+"/baseline.json", baseline)
}

func (s *Shadow) current(arrayID string) (shadowBaseline, error) {
	var baseline shadowBaseline
	err := s.fs.ReadJSON("trackers/shadow/"+arrayID+"/baseline.json", &baseline)
	return baseline, err
}

func (s *Shadow) Limit(arrayID string) (float64, error) {
	var baseline shadowBaseline
	if err := s.fs.ReadJSON("trackers/shadow/"+arrayID+"/baseline.json", &baseline); err != nil {
		return 0, fmt.Errorf("shadow baseline for array %s: %w", arrayID, err)
	}
	return baseline.StopAngle, nil
}

func stopAngleFor(spacing float64) float64 {
	if spacing <= 0 {
		return 0
	}
	angle := 90 - math.Atan(12/spacing)*180/math.Pi
	if angle < 0 {
		return 0
	}
	return angle
}
