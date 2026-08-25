package irrad

import (
	"path/filepath"
	"testing"

	"pvstation/internal/inverter"
	"pvstation/internal/store"
)

// newSetup wires a BandManager against an inverter store backed by a temp
// FileStore so Apply can mutate a real inverter record.
func newSetup(t *testing.T, invID, arrayID string) (*BandManager, *inverter.Store) {
	t.Helper()
	root := t.TempDir()
	fs, err := store.New(filepath.Join(root, "data"))
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	invStore := inverter.NewStore(fs)
	if err := invStore.Add(inverter.Inverter{
		ID: invID, ArrayID: arrayID, Name: "test", Band: "low", BandSeq: 0,
	}); err != nil {
		t.Fatalf("invStore.Add: %v", err)
	}
	irrStore := NewStore(fs)
	bm := NewBandManager(irrStore, inverter.NewMPPT(invStore), fs)
	return bm, invStore
}

// MPPT switching must run only after the irradiance band is committed, and the
// inverter's Band/BandSeq must match the committed band — otherwise cloud-band
// transitions leave the inverter on a pending band and the power curve sawtooths.
func TestApplySwitchesAfterCommitAndMatchesCommittedBand(t *testing.T) {
	const invID, arrayID = "inv-01", "arr-01"
	bm, invStore := newSetup(t, invID, arrayID)

	band, err := bm.Apply(invID, arrayID, 850) // high band
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if band.Name != "high" || band.Seq != 1 {
		t.Fatalf("expected committed high#1, got %s#%d", band.Name, band.Seq)
	}

	// The committed band must be persisted before the MPPT switch.
	committed, err := bm.Committed(arrayID)
	if err != nil {
		t.Fatalf("Committed: %v", err)
	}
	if committed != band {
		t.Fatalf("committed %v != returned %v", committed, band)
	}

	// Inverter MPPT band must match the committed band (name + seq).
	inv, err := invStore.Get(invID)
	if err != nil {
		t.Fatalf("invStore.Get: %v", err)
	}
	if inv.Band != band.Name || inv.BandSeq != band.Seq {
		t.Fatalf("inverter band %s#%d != committed %s#%d",
			inv.Band, inv.BandSeq, band.Name, band.Seq)
	}
}

// A second Apply advances the sequence and the inverter must follow it — the
// old bug pinned Seq to 0 on every switch, so the inverter never tracked the
// rising committed sequence.
func TestApplyAdvancesSeqAndInverterFollows(t *testing.T) {
	const invID, arrayID = "inv-01", "arr-01"
	bm, invStore := newSetup(t, invID, arrayID)

	first, err := bm.Apply(invID, arrayID, 850) // high#1
	if err != nil {
		t.Fatalf("Apply #1: %v", err)
	}
	second, err := bm.Apply(invID, arrayID, 150) // low#2
	if err != nil {
		t.Fatalf("Apply #2: %v", err)
	}
	if second.Seq != first.Seq+1 {
		t.Fatalf("seq did not advance: %d -> %d", first.Seq, second.Seq)
	}

	inv, err := invStore.Get(invID)
	if err != nil {
		t.Fatalf("invStore.Get: %v", err)
	}
	if inv.Band != second.Name || inv.BandSeq != second.Seq {
		t.Fatalf("inverter band %s#%d != second committed %s#%d",
			inv.Band, inv.BandSeq, second.Name, second.Seq)
	}
}
