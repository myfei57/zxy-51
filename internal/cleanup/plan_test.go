package cleanup

import (
	"testing"

	"pvstation/internal/store"
	"pvstation/internal/yield"
)

// newSoilingOrFail seeds a soiling ratio for the given string on disk and in
// the in-memory cache, failing the test if the write does not stick.
func newSoilingOrFail(t *testing.T, fs *store.FileStore, stringID string, ratio float64) *yield.Soiling {
	t.Helper()
	s := yield.NewSoiling(fs)
	if err := s.Record(stringID, ratio); err != nil {
		t.Fatalf("seed soiling %s=%v: %v", stringID, ratio, err)
	}
	return s
}

func newFileStore(t *testing.T) *store.FileStore {
	t.Helper()
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	return fs
}

// TestPlannerNextUsesCurrentSoiling guards the core requirement: a plan's
// schedule and Soiling basis must reflect the *current* soiling reading, not a
// value captured before an earlier write/reset. With intervalDays=14 and
// soiling 0.4 the next wash is 8 days out (14 - ceil(0.4*14) = 14 - 6).
func TestPlannerNextUsesCurrentSoiling(t *testing.T) {
	fs := newFileStore(t)
	s := newSoilingOrFail(t, fs, "s-01", 0.4)
	planner := NewPlanner(fs, s, 14)

	plan, err := planner.Next("s-01", "arr-01")
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if plan.Soiling != 0.4 {
		t.Fatalf("plan basis = %v, want 0.4 (current soiling)", plan.Soiling)
	}
	if plan.DaysUntilNext != 8 {
		t.Fatalf("DaysUntilNext = %d, want 8", plan.DaysUntilNext)
	}
}

// TestPlannerWashSchedulesOnCleanedState reproduces the reported bug: after a
// wash resets soiling to 0, the post-wash plan must be based on the cleaned
// state (soiling 0 → full 14-day interval), not the pre-wash 0.4 reading. The
// original code called Next before Reset and left the cache stale, so the plan
// read the very dirt that had just been washed off.
func TestPlannerWashSchedulesOnCleanedState(t *testing.T) {
	fs := newFileStore(t)
	s := newSoilingOrFail(t, fs, "s-01", 0.4)
	planner := NewPlanner(fs, s, 14)

	plan, err := planner.Wash("s-01", "arr-01")
	if err != nil {
		t.Fatalf("Wash: %v", err)
	}

	if plan.Soiling != 0 {
		t.Fatalf("post-wash plan basis = %v, want 0 (soiling reset to clean)", plan.Soiling)
	}
	if plan.DaysUntilNext != 14 {
		t.Fatalf("post-wash DaysUntilNext = %d, want 14 (full interval from clean)", plan.DaysUntilNext)
	}

	// The persisted soiling reading must reflect the reset so a later plan
	// (the "three days later" reschedule) also uses the cleaned value.
	got, err := s.Read("s-01")
	if err != nil {
		t.Fatalf("read after wash: %v", err)
	}
	if got != 0 {
		t.Fatalf("soiling after wash = %v, want 0", got)
	}
}

// TestPlannerRescheduleAfterWashUsesLatest reproduces the exact symptom:
// washing then re-planning (the spurious reschedule three days later) must
// not reuse the pre-wash soiling. Before the fix the cache stayed at 0.4 and
// the second plan scheduled another wash 8 days out, producing the extra
// water/labor cost. After the fix it schedules the full 14-day interval.
func TestPlannerRescheduleAfterWashUsesLatest(t *testing.T) {
	fs := newFileStore(t)
	s := newSoilingOrFail(t, fs, "s-01", 0.4)
	planner := NewPlanner(fs, s, 14)

	if _, err := planner.Wash("s-01", "arr-01"); err != nil {
		t.Fatalf("Wash: %v", err)
	}

	// A fresh plan (simulating the later reschedule) reads the current state.
	plan, err := planner.Next("s-01", "arr-01")
	if err != nil {
		t.Fatalf("Next after wash: %v", err)
	}
	if plan.Soiling != 0 {
		t.Fatalf("reschedule basis = %v, want 0 (latest post-wash soiling)", plan.Soiling)
	}
	if plan.DaysUntilNext != 14 {
		t.Fatalf("reschedule DaysUntilNext = %d, want 14 (full interval after wash)", plan.DaysUntilNext)
	}
}
