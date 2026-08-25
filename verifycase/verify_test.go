package verifycase

import (
	"testing"

	"pvstation/internal/inverter"
	"pvstation/internal/irrad"
	"pvstation/internal/store"
)

func TestPvMpptBandOrder(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	invStore := inverter.NewStore(fs)
	if err := invStore.Add(inverter.Inverter{ID: "inv-1", ArrayID: "arr-1", Name: "一号逆变器", Band: "low", BandSeq: 0}); err != nil {
		t.Fatal(err)
	}
	mppt := inverter.NewMPPT(invStore)
	irrStore := irrad.NewStore(fs)
	bandMgr := irrad.NewBandManager(irrStore, mppt, fs)
	band, err := bandMgr.Apply("inv-1", "arr-1", 850)
	if err != nil {
		t.Fatal(err)
	}
	item, err := invStore.Get("inv-1")
	if err != nil {
		t.Fatal(err)
	}
	if item.Band != band.Name || item.BandSeq != band.Seq {
		t.Fatalf("mppt must track the committed band: got %s#%d want %s#%d", item.Band, item.BandSeq, band.Name, band.Seq)
	}
}
