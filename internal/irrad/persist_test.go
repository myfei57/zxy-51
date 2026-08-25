package irrad

import (
	"os"
	"path/filepath"
	"testing"

	"pvstation/internal/store"
	"pvstation/internal/tracker"
)

// newFixture wires a Mover and an irrad Store against a fresh FileStore so the
// Persistister's persist-then-move ordering can be exercised end to end,
// including a simulated restart that re-reads everything from disk.
func newFixture(t *testing.T) (*Persister, *tracker.Mover, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "data")
	fs, err := store.New(root)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	tkStore := tracker.NewStore(fs)
	if err := tkStore.Add(tracker.Tracker{
		ID: "t-01", ArrayID: "arr-01", RowID: "r-01",
		Name: "一号支架", BaseAngle: 20,
	}); err != nil {
		t.Fatalf("tracker add: %v", err)
	}
	calc := tracker.NewCalculator(60)
	mover := tracker.NewMover(tkStore, fs)
	irrStore := NewStore(fs)
	return NewPersister(irrStore, mover, calc), mover, root
}

// TestApplyAndMovePersistsBeforeMoving reproduces the reported incident:
// irradiance rising 300 -> 900 W/m2 drives a tracker move. After the call the
// angle record must reference the just-persisted reading id, so that a restart
// restores the new angle rather than falling back to the base angle.
func TestApplyAndMovePersistsBeforeMoving(t *testing.T) {
	persister, _, root := newFixture(t)

	// Morning ramp from 300 to 900 W/m2: the high irradiance moves the tracker.
	if _, err := persister.ApplyAndMove("arr-01", "t-01", 900); err != nil {
		t.Fatalf("ApplyAndMove: %v", err)
	}

	// The move must be durable: the latest angle record references a reading id.
	moverFS, err := store.New(root)
	if err != nil {
		t.Fatalf("store.New restart: %v", err)
	}
	rows, err := moverFS.ReadJSONL("trackers/t-01/angles.jsonl")
	if err != nil {
		t.Fatalf("read angles: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("no angle records persisted")
	}
	last := rows[len(rows)-1]
	if rid, _ := last["ReadingID"].(string); rid == "" {
		t.Fatalf("angle record not durable: empty ReadingID (row=%v)", last)
	}

	// Simulate a process restart: re-construct the Mover from disk only (the
	// in-memory mirror is gone) and restore. The tracker must keep the moved
	// angle (900/1000*60 = 54), not regress to BaseAngle 20.
	restoredStore := tracker.NewStore(moverFS)
	restoredMover := tracker.NewMover(restoredStore, moverFS)
	got, err := restoredMover.Restore("t-01")
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got.Angle != 54 {
		t.Fatalf("angle lost on restart: got %v want 54 (base 20 would mean the move was discarded)", got.Angle)
	}
}

// TestMoveRejectsEmptyReadingID guards the durability contract: a move that
// cannot point at a persisted reading must fail loudly instead of writing a
// non-durable angle record that silently evaporates on restart.
func TestMoveRejectsEmptyReadingID(t *testing.T) {
	root := filepath.Join(t.TempDir(), "data")
	fs, err := store.New(root)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	tkStore := tracker.NewStore(fs)
	if err := tkStore.Add(tracker.Tracker{ID: "t-02", ArrayID: "arr-01", BaseAngle: 20}); err != nil {
		t.Fatalf("tracker add: %v", err)
	}
	mover := tracker.NewMover(tkStore, fs)

	if _, err := mover.Move("t-02", 40, ""); err != tracker.ErrNotDurable {
		t.Fatalf("Move with empty readingID: got err=%v want %v", err, tracker.ErrNotDurable)
	}

	// Nothing angle-related should have been written.
	if _, err := os.Stat(filepath.Join(root, "trackers", "t-02", "angles.jsonl")); err == nil {
		t.Fatal("angles.jsonl was written despite non-durable move")
	}
}
