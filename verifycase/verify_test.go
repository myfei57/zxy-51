package verifycase

import (
	"testing"

	"pvstation/internal/array"
	"pvstation/internal/store"
	"pvstation/internal/tracker"
)

func TestPvTrackerShadowBaselineFresh(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	arrays := array.NewManager(fs)
	if _, err := arrays.Create("arr-1", "ns-1", "A1", 8, 480); err != nil {
		t.Fatal(err)
	}
	shadow := tracker.NewShadow(fs)
	spacing := array.NewSpacing(arrays, shadow)
	if _, err := spacing.SetRowSpacing("arr-1", 8); err != nil {
		t.Fatal(err)
	}
	if err := shadow.RefreshBaseline("arr-1", 8); err != nil {
		t.Fatal(err)
	}
	oldLimit, err := shadow.Limit("arr-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := spacing.SetRowSpacing("arr-1", 18); err != nil {
		t.Fatal(err)
	}
	newLimit, err := shadow.Limit("arr-1")
	if err != nil {
		t.Fatal(err)
	}
	if newLimit <= oldLimit {
		t.Fatalf("shadow baseline must follow the widened spacing: old=%v new=%v", oldLimit, newLimit)
	}
}
