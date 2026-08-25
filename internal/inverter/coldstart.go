package inverter

import (
	"pvstation/internal/temp"
)

const warmWindowMinutes = 30

type ColdStart struct {
	store  *Store
	sensor *temp.Sensor
}

func NewColdStart(store *Store, sensor *temp.Sensor) *ColdStart {
	return &ColdStart{store: store, sensor: sensor}
}

func (c *ColdStart) Verdict(invID, panelID string) (bool, error) {
	item, err := c.store.Get(invID)
	if err != nil {
		return false, err
	}
	settled, err := c.sensor.Settled(panelID, warmWindowMinutes)
	if err != nil {
		return false, err
	}
	if settled >= 15 {
		item.ColdStart = false
	} else {
		item.ColdStart = true
	}
	if err := c.store.Save(item); err != nil {
		return false, err
	}
	return item.ColdStart, nil
}

func (c *ColdStart) Apply(invID, panelID string) (Inverter, error) {
	item, err := c.store.Get(invID)
	if err != nil {
		return Inverter{}, err
	}
	cold, err := c.Verdict(invID, panelID)
	if err != nil {
		return Inverter{}, err
	}
	if cold {
		item.Band = "low"
		item.BandSeq = 0
	}
	if err := c.store.Save(item); err != nil {
		return Inverter{}, err
	}
	return item, nil
}
