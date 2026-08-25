package verifycase

import (
	"testing"

	"pvstation/internal/array"
	"pvstation/internal/store"
	"pvstation/internal/yield"
)

func TestPvStringMappingFresh(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	strings := array.NewStringStore(fs)
	wiring := array.NewWiring(fs)
	faults := yield.NewFaultStore(fs, strings)
	for _, str := range []array.String{
		{ID: "s-3", ArrayID: "arr-1", Name: "S3", Port: 3, PanelCount: 24, PanelRating: 500, Model: "M10"},
		{ID: "s-5", ArrayID: "arr-1", Name: "S5", Port: 5, PanelCount: 24, PanelRating: 500, Model: "M10"},
	} {
		if err := strings.Add(str); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := faults.Attribute("arr-1", 3, "under-current"); err != nil {
		t.Fatal(err)
	}
	if err := wiring.Rewire("arr-1", 3, "s-5"); err != nil {
		t.Fatal(err)
	}
	fault, err := faults.Attribute("arr-1", 3, "under-current")
	if err != nil {
		t.Fatal(err)
	}
	if fault.StringID != "s-5" {
		t.Fatalf("fault attribution must follow the re-wired mapping: got %s want s-5", fault.StringID)
	}
}
