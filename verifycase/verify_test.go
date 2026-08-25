package verifycase

import (
	"testing"
	"time"

	"pvstation/internal/cleanup"
	"pvstation/internal/store"
	"pvstation/internal/yield"
)

func TestPvSoilingLossOrder(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	soiling := yield.NewSoiling(fs)
	records := cleanup.NewRecordStore(fs)
	loss := yield.NewLoss(fs, soiling, records)
	if err := soiling.Record("s-1", 0.5); err != nil {
		t.Fatal(err)
	}
	rec := records.NewRecord("arr-1", "s-1", 10)
	if err := records.Apply(rec, soiling); err != nil {
		t.Fatal(err)
	}
	today := time.Now().UTC().Format("2006-01-02")
	lost, err := loss.ComputeDay("arr-1", "s-1", today, 100)
	if err != nil {
		t.Fatal(err)
	}
	if lost > 0.01 {
		t.Fatalf("soiling loss must reflect the applied cleaning record: got %v kWh", lost)
	}
}
