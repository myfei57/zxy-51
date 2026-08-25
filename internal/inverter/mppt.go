package inverter

import (
	"errors"
)

var ErrUncommittedBand = errors.New("mppt band is not committed")

type Band struct {
	Name string
	Seq  int
}

type MPPT struct {
	store *Store
}

func NewMPPT(store *Store) *MPPT {
	return &MPPT{store: store}
}

func (m *MPPT) Switch(invID string, band Band) (Inverter, error) {
	if band.Seq <= 0 {
		return Inverter{}, ErrUncommittedBand
	}
	item, err := m.store.Get(invID)
	if err != nil {
		return Inverter{}, err
	}
	item.Band = band.Name
	item.BandSeq = band.Seq
	if err := m.store.Save(item); err != nil {
		return Inverter{}, err
	}
	return item, nil
}
