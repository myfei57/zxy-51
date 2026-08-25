package irrad

import (
	"fmt"
	"time"

	"pvstation/internal/inverter"
	"pvstation/internal/store"
)

type committedBand struct {
	Name string
	Seq  int
	At   time.Time
}

type BandManager struct {
	store *Store
	mppt  *inverter.MPPT
	fs    *store.FileStore
}

func NewBandManager(store *Store, mppt *inverter.MPPT, fs *store.FileStore) *BandManager {
	return &BandManager{store: store, mppt: mppt, fs: fs}
}

func (m *BandManager) BandFor(irr float64) string {
	switch {
	case irr < 300:
		return "low"
	case irr < 700:
		return "medium"
	default:
		return "high"
	}
}

func (m *BandManager) Commit(arrayID, bandName string) (inverter.Band, error) {
	last, err := m.Committed(arrayID)
	if err != nil {
		return inverter.Band{}, err
	}
	band := inverter.Band{Name: bandName, Seq: last.Seq + 1}
	record := committedBand{Name: bandName, Seq: band.Seq, At: time.Now().UTC()}
	if err := m.fs.WriteJSON("irrad/"+arrayID+"/band.json", record); err != nil {
		return inverter.Band{}, err
	}
	return band, nil
}

func (m *BandManager) Committed(arrayID string) (inverter.Band, error) {
	var record committedBand
	if err := m.fs.ReadJSON("irrad/"+arrayID+"/band.json", &record); err != nil {
		return inverter.Band{}, nil
	}
	return inverter.Band{Name: record.Name, Seq: record.Seq}, nil
}

func (m *BandManager) Apply(invID, arrayID string, irr float64) (inverter.Band, error) {
	name := m.BandFor(irr)
	if err := m.switchPending(invID, arrayID, name); err != nil {
		return inverter.Band{}, err
	}
	committed, err := m.Commit(arrayID, name)
	if err != nil {
		return inverter.Band{}, err
	}
	return committed, nil
}

func (m *BandManager) Describe(band inverter.Band) string {
	return fmt.Sprintf("%s#%d", band.Name, band.Seq)
}

func (m *BandManager) switchPending(invID, arrayID, name string) error {
	pending := inverter.Band{Name: name}
	if _, err := m.mppt.Switch(invID, pending); err != nil {
		return err
	}
	record := m.pendingRecord(name)
	return m.fs.WriteJSON("irrad/"+arrayID+"/pending.json", record)
}

func (m *BandManager) pendingRecord(name string) committedBand {
	return committedBand{Name: name, Seq: 0, At: time.Now().UTC()}
}
