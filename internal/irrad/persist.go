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
	item, err := p.mover.Move(trackerID, angle, "")
	if err != nil {
		return tracker.Tracker{}, err
	}
	if _, err := p.store.Save(Reading{ArrayID: arrayID, Irradiance: wm2}); err != nil {
		return tracker.Tracker{}, err
	}
	return item, nil
}

func (p *Persister) RestoreTracker(id string) (tracker.Tracker, error) {
	return p.mover.Restore(id)
}
