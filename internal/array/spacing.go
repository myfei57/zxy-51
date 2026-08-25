package array

import (
	"time"
)

type ShadowBaselineService interface {
	RefreshBaseline(arrayID string, spacing float64) error
}

type Spacing struct {
	arrays *Manager
	shadow ShadowBaselineService
}

func NewSpacing(arrays *Manager, shadow ShadowBaselineService) *Spacing {
	return &Spacing{arrays: arrays, shadow: shadow}
}

func (s *Spacing) SetRowSpacing(arrayID string, meters float64) (Array, error) {
	item, err := s.arrays.Get(arrayID)
	if err != nil {
		return Array{}, err
	}
	item.RowSpacing = meters
	item.CreatedAt = time.Now().UTC()
	if err := s.arrays.Save(item); err != nil {
		return Array{}, err
	}
	if err := s.shadow.RefreshBaseline(arrayID, meters); err != nil {
		return Array{}, err
	}
	return item, nil
}
