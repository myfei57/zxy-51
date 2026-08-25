package verifycase

import (
	"testing"

	"pvstation/internal/cleanup"
	"pvstation/internal/store"
	"pvstation/internal/yield"
)

func TestPvCleanupPlanFreshSoiling(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	soiling := yield.NewSoiling(fs)
	planner := cleanup.NewPlanner(fs, soiling, 14)
	if err := soiling.Record("s-1", 0.8); err != nil {
		t.Fatal(err)
	}
	plan, err := planner.Wash("s-1", "arr-1")
	if err != nil {
		t.Fatal(err)
	}
	ratio, err := soiling.Read("s-1")
	if err != nil {
		t.Fatal(err)
	}
	if plan.DaysUntilNext < 10 {
		t.Fatalf("next wash must be scheduled far out after a wash: got %d days", plan.DaysUntilNext)
	}
	if ratio != 0 {
		t.Fatalf("soiling must be reset after a wash: got %v", ratio)
	}
}
