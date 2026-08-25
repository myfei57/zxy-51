package verifycase

import (
	"testing"

	"pvstation/internal/irrad"
	"pvstation/internal/store"
	"pvstation/internal/tracker"
)

func TestPvTrackerAfterIrradPersist(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	trkStore := tracker.NewStore(fs)
	mover := tracker.NewMover(trkStore, fs)
	calc := tracker.NewCalculator(60)
	irrStore := irrad.NewStore(fs)
	persister := irrad.NewPersister(irrStore, mover, calc)
	if err := trkStore.Add(tracker.Tracker{ID: "t-1", ArrayID: "arr-1", RowID: "r-1", Name: "T1", BaseAngle: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := persister.ApplyAndMove("arr-1", "t-1", 800); err != nil {
		t.Fatal(err)
	}
	if _, err := persister.ApplyAndMove("arr-1", "t-1", 300); err != nil {
		t.Fatal(err)
	}
	restored, err := persister.RestoreTracker("t-1")
	if err != nil {
		t.Fatal(err)
	}
	want := calc.Angle(300)
	if restored.Angle != want {
		t.Fatalf("restart must restore the angle of the persisted irradiance: got %v want %v", restored.Angle, want)
	}
}
