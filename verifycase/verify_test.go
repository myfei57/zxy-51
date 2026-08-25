package verifycase

import (
	"testing"

	"pvstation/internal/array"
	"pvstation/internal/store"
	"pvstation/internal/yield"
)

func TestPvYieldBaselineAfterReplace(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	strings := array.NewStringStore(fs)
	baseline := yield.NewBaseline(fs)
	replacer := array.NewReplacer(strings, baseline)
	if err := strings.Add(array.String{ID: "s-1", ArrayID: "arr-1", Name: "S1", Port: 1, PanelCount: 20, PanelRating: 400, Model: "M10-400"}); err != nil {
		t.Fatal(err)
	}
	if err := baseline.Refresh("s-1", 400); err != nil {
		t.Fatal(err)
	}
	before, err := baseline.Get("s-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := replacer.Replace("s-1", 20, 600, "M12-600"); err != nil {
		t.Fatal(err)
	}
	after, err := baseline.Get("s-1")
	if err != nil {
		t.Fatal(err)
	}
	if after <= before {
		t.Fatalf("baseline must follow the new panel rating: before=%v after=%v", before, after)
	}
}
