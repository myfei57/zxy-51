package main

import (
	"fmt"

	"pvstation/internal/array"
	"pvstation/internal/console"
	"pvstation/internal/inverter"
	"pvstation/internal/ns"
	"pvstation/internal/tracker"
)

func Seed(deps console.Deps) error {
	if _, err := deps.Namespaces.Create("ns-park-a", "A区光伏电站", "site-01"); err != nil {
		return err
	}
	rows := []ns.Row{
		{ID: "r-01", NamespaceID: "ns-park-a", Name: "一排", Orientation: "W", Index: 0},
		{ID: "r-02", NamespaceID: "ns-park-a", Name: "二排", Orientation: "S", Index: 1},
		{ID: "r-03", NamespaceID: "ns-park-a", Name: "三排", Orientation: "E", Index: 2},
	}
	for _, row := range rows {
		if err := deps.Rows.AddRow(row); err != nil {
			return err
		}
		if err := deps.Registry.Register(row.ID, row.NamespaceID); err != nil {
			return err
		}
	}
	if _, err := deps.Arrays.Create("arr-01", "ns-park-a", "一区阵列", 12, 480); err != nil {
		return err
	}
	if _, err := deps.Spacing.SetRowSpacing("arr-01", 12); err != nil {
		return err
	}
	strings := []struct {
		ID          string
		Port        int
		PanelRating float64
		Model       string
	}{
		{ID: "s-01", Port: 1, PanelRating: 500, Model: "M10-500"},
		{ID: "s-02", Port: 2, PanelRating: 500, Model: "M10-500"},
		{ID: "s-03", Port: 3, PanelRating: 500, Model: "M10-500"},
	}
	for _, item := range strings {
		str := array.String{
			ID:          item.ID,
			ArrayID:     "arr-01",
			Name:        "组串-" + item.ID,
			Port:        item.Port,
			PanelCount:  24,
			PanelRating: item.PanelRating,
			Model:       item.Model,
		}
		if err := deps.Strings.Add(str); err != nil {
			return err
		}
		if err := deps.Baseline.Refresh(str.ID, str.PanelRating); err != nil {
			return err
		}
	}
	trackers := []struct {
		ID        string
		RowID     string
		BaseAngle float64
	}{
		{ID: "t-01", RowID: "r-01", BaseAngle: 20},
		{ID: "t-02", RowID: "r-02", BaseAngle: 20},
		{ID: "t-03", RowID: "r-03", BaseAngle: 20},
	}
	for _, item := range trackers {
		trk := tracker.Tracker{
			ID:        item.ID,
			ArrayID:   "arr-01",
			RowID:     item.RowID,
			Name:      "跟踪支架-" + item.ID,
			BaseAngle: item.BaseAngle,
		}
		if err := deps.Trackers.Add(trk); err != nil {
			return err
		}
	}
	inverters := []inverter.Inverter{
		{ID: "inv-01", ArrayID: "arr-01", Name: "一号逆变器", Band: "low"},
		{ID: "inv-02", ArrayID: "arr-01", Name: "二号逆变器", Band: "low"},
	}
	for _, item := range inverters {
		if err := deps.Inverters.Add(item); err != nil {
			return err
		}
	}
	if _, err := deps.Sampler.Record("arr-01", 850); err != nil {
		return err
	}
	if _, err := deps.Persister.ApplyAndMove("arr-01", "t-01", 850); err != nil {
		return err
	}
	if _, err := deps.Bands.Apply("inv-01", "arr-01", 850); err != nil {
		return err
	}
	for _, celsius := range []float64{5, 18, 32} {
		if err := deps.Sensor.Sample("panel-01", celsius); err != nil {
			return err
		}
	}
	if _, err := deps.ColdStart.Apply("inv-02", "panel-01"); err != nil {
		return err
	}
	if err := deps.Soiling.Record("s-01", 0.4); err != nil {
		return err
	}
	if _, err := deps.Planner.Next("s-01", "arr-01"); err != nil {
		return err
	}
	if _, err := deps.Limiter.LimitExports("arr-01", 1000); err != nil {
		return err
	}
	if _, err := deps.Limiter.ApplyLimit("inv-01", 500, 600); err != nil {
		return err
	}
	if _, err := deps.Exports.Record("inv-01", 500); err != nil {
		return err
	}
	if _, err := deps.Quotas.Allocate("arr-01", "2026-08", 120000); err != nil {
		return err
	}
	if _, err := deps.Ledger.Post("arr-01", "2026-08", 30000); err != nil {
		return err
	}
	if _, err := deps.Account.RecordDay("arr-01", "s-01", "2026-08-24", 2000); err != nil {
		return err
	}
	if _, err := deps.Audit.Record("seed_complete", "pvstation", "demo data loaded"); err != nil {
		return err
	}
	if _, err := deps.Alarms.Raise("info", "seed", "demo data ready"); err != nil {
		return err
	}
	fmt.Println("seed complete, data root", deps.FS.Root())
	return nil
}
