package verifycase

import (
	"testing"
	"time"

	"pvstation/internal/inverter"
	"pvstation/internal/store"
	"pvstation/internal/temp"
)

func TestPvInverterColdStartStable(t *testing.T) {
	fs, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tempStore := temp.NewStore(fs)
	panels := temp.NewPanel(tempStore)
	sensor := temp.NewSensor(panels)
	invStore := inverter.NewStore(fs)
	if err := invStore.Add(inverter.Inverter{ID: "inv-1", ArrayID: "arr-1", Name: "一号逆变器", ColdStart: true}); err != nil {
		t.Fatal(err)
	}
	cold := inverter.NewColdStart(invStore, sensor)
	now := time.Now().UTC()
	for _, sample := range []temp.Reading{
		{PanelID: "panel-1", Celsius: 22, At: now.Add(-15 * time.Minute)},
		{PanelID: "panel-1", Celsius: 26, At: now.Add(-10 * time.Minute)},
		{PanelID: "panel-1", Celsius: 28, At: now.Add(-5 * time.Minute)},
		{PanelID: "panel-1", Celsius: 4, At: now},
	} {
		if err := tempStore.Add(sample); err != nil {
			t.Fatal(err)
		}
	}
	verdict, err := cold.Verdict("inv-1", "panel-1")
	if err != nil {
		t.Fatal(err)
	}
	if verdict {
		t.Fatalf("a warm morning after restart must not be judged cold")
	}
}
