package array

import (
	"time"
)

type BaselineNotifier interface {
	Refresh(stringID string, rating float64) error
}

type Replacer struct {
	strings  *StringStore
	baseline BaselineNotifier
}

func NewReplacer(strings *StringStore, baseline BaselineNotifier) *Replacer {
	return &Replacer{strings: strings, baseline: baseline}
}

func (r *Replacer) Replace(stringID string, panelCount int, rating float64, model string) (String, error) {
	str, err := r.strings.Get(stringID)
	if err != nil {
		return String{}, err
	}
	str.PanelCount = panelCount
	str.PanelRating = rating
	str.Model = model
	str.CreatedAt = time.Now().UTC()
	if err := r.strings.Save(str); err != nil {
		return String{}, err
	}
	if err := r.baseline.Refresh(str.ID, rating); err != nil {
		return String{}, err
	}
	return str, nil
}
