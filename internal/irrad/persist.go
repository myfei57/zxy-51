package irrad

import (
	"pvstation/internal/tracker"
)

type Persister struct {
	store *Store
	mover *tracker.Mover
	calc  tracker.Calculator
}

func NewPersister(store *Store, mover *tracker.Mover, calc tracker.Calculator) *Persister {
	return &Persister{store: store, mover: mover, calc: calc}
}

func (p *Persister) ApplyAndMove(arrayID, trackerID string, wm2 float64) (tracker.Tracker, error) {
	angle := p.calc.Angle(wm2)
	// Persist the irradiance reading first so the subsequent tracker move can
	// reference it. Moving before the reading is on disk leaves the angle
	// record non-durable (empty ReadingID): after a restart Restore discards
	// the adjustment and falls back to the base angle, losing generation.
	reading, err := p.store.Save(Reading{ArrayID: arrayID, Irradiance: wm2})
	if err != nil {
		return tracker.Tracker{}, err
	}
	item, err := p.mover.Move(trackerID, angle, reading.ID)
	if err != nil {
		return tracker.Tracker{}, err
	}
	return item, nil
}

func (p *Persister) RestoreTracker(id string) (tracker.Tracker, error) {
	return p.mover.Restore(id)
}
