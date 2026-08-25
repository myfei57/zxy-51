package temp

import (
	"errors"
	"time"
)

var (
	errEmptyPanel = errors.New("panel id is required")
	errNoReading  = errors.New("no temperature reading")
)

type Panel struct {
	store *Store
}

func NewPanel(store *Store) *Panel {
	return &Panel{store: store}
}

func (p *Panel) Sample(panelID string, celsius float64) error {
	return p.store.Add(Reading{PanelID: panelID, Celsius: celsius, At: time.Now().UTC()})
}

func (p *Panel) Read(panelID string) (float64, error) {
	reading, err := p.store.Last(panelID)
	if err != nil {
		return 0, err
	}
	return reading.Celsius, nil
}

func (p *Panel) Settled(panelID string, windowMinutes int) (float64, error) {
	readings, err := p.windowed(panelID, windowMinutes)
	if err != nil {
		return 0, err
	}
	if len(readings) == 0 {
		return 0, errNoReading
	}
	return p.stabilize(readings), nil
}

func (p *Panel) windowed(panelID string, windowMinutes int) ([]Reading, error) {
	return p.store.Since(panelID, windowMinutes)
}

func (p *Panel) stabilize(readings []Reading) float64 {
	return readings[0].Celsius
}
