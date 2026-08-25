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
	committed, err := m.Commit(arrayID, name)
	if err != nil {
		return inverter.Band{}, err
	}
	if err := m.switchCommitted(invID, arrayID, committed); err != nil {
		return inverter.Band{}, err
	}
	return committed, nil
}

func (m *BandManager) Describe(band inverter.Band) string {
	return fmt.Sprintf("%s#%d", band.Name, band.Seq)
}

// switchCommitted drives the inverter MPPT to the band that has already been
// committed to irrad/<arrayID>/band.json. MPPT switching intentionally runs
// after the band commit so the inverter never latches onto a pending band
// whose sequence has not been finalized — during fast-moving cloud windows
// that lag produced mismatched MPPT/irradiance bands and a jagged power curve.
func (m *BandManager) switchCommitted(invID, arrayID string, band inverter.Band) error {
	if band.Seq == 0 {
		return inverter.ErrUncommittedBand
	}
	if _, err := m.mppt.Switch(invID, band); err != nil {
		return err
	}
	return nil
}
