package main

import (
	"fmt"
	"log"

	"pvstation/internal/array"
	"pvstation/internal/audit"
	"pvstation/internal/cleanup"
	"pvstation/internal/console"
	"pvstation/internal/grid"
	"pvstation/internal/inverter"
	"pvstation/internal/irrad"
	"pvstation/internal/ns"
	"pvstation/internal/quota"
	"pvstation/internal/store"
	"pvstation/internal/temp"
	"pvstation/internal/tracker"
	"pvstation/internal/yield"
)

func main() {
	cfg := ParseConfig()
	fs, err := store.New(cfg.Data)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	namespaces := ns.NewManager(fs)
	rows := ns.NewRowStore(fs)
	registry := ns.NewRegistry(fs)
	arrays := array.NewManager(fs)
	strings := array.NewStringStore(fs)
	baseline := yield.NewBaseline(fs)
	estimator := yield.NewEstimator(baseline)
	soiling := yield.NewSoiling(fs)
	replacer := array.NewReplacer(strings, baseline)
	shadow := tracker.NewShadow(fs)
	spacing := array.NewSpacing(arrays, shadow)
	wiring := array.NewWiring(fs)
	trackers := tracker.NewStore(fs)
	calc := tracker.NewCalculator(60)
	mover := tracker.NewMover(trackers, fs)
	stower := tracker.NewStower(trackers, rows, fs)
	locker := tracker.NewLocker(trackers)
	irrStore := irrad.NewStore(fs)
	sampler := irrad.NewSampler(irrStore)
	invStore := inverter.NewStore(fs)
	mppt := inverter.NewMPPT(invStore)
	bands := irrad.NewBandManager(irrStore, mppt, fs)
	persister := irrad.NewPersister(irrStore, mover, calc)
	tempStore := temp.NewStore(fs)
	panels := temp.NewPanel(tempStore)
	sensor := temp.NewSensor(panels)
	cold := inverter.NewColdStart(invStore, sensor)
	ramper := inverter.NewRamper(invStore)
	records := cleanup.NewRecordStore(fs)
	planner := cleanup.NewPlanner(fs, soiling, 14)
	washer := cleanup.NewWasher(records, planner)
	account := yield.NewAccount(fs, baseline, estimator, soiling)
	faults := yield.NewFaultStore(fs, strings)
	loss := yield.NewLoss(fs, soiling, records)
	contracts := grid.NewContractStore(fs)
	limiter := grid.NewLimiter(fs, invStore, ramper, contracts)
	snap := store.NewSnapshot(fs, "pvstation")
	exports := grid.NewExport(fs, limiter, snap)
	quotas := quota.NewManager(fs)
	ledger := quota.NewLedger(fs, quotas, snap)
	reconciler := quota.NewReconciler(quotas, ledger, contracts)
	recorder := audit.NewRecorder(fs)
	alarms := audit.NewAlarmStore(fs)

	deps := console.Deps{
		FS:         fs,
		Namespaces: namespaces,
		Rows:       rows,
		Registry:   registry,
		Arrays:     arrays,
		Strings:    strings,
		Replacer:   replacer,
		Spacing:    spacing,
		Wiring:     wiring,
		Trackers:   trackers,
		Calculator: calc,
		Mover:      mover,
		Stower:     stower,
		Locker:     locker,
		Shadow:     shadow,
		Irrad:      irrStore,
		Sampler:    sampler,
		Bands:      bands,
		Persister:  persister,
		Inverters:  invStore,
		MPPT:       mppt,
		Ramper:     ramper,
		ColdStart:  cold,
		TempStore:  tempStore,
		Sensor:     sensor,
		Records:    records,
		Planner:    planner,
		Washer:     washer,
		Baseline:   baseline,
		Estimator:  estimator,
		Soiling:    soiling,
		Account:    account,
		Faults:     faults,
		Loss:       loss,
		Contracts:  contracts,
		Limiter:    limiter,
		Exports:    exports,
		Quotas:     quotas,
		Ledger:     ledger,
		Reconciler: reconciler,
		Audit:      recorder,
		Alarms:     alarms,
		WebRoot:    cfg.Web,
	}

	if err := Seed(deps); err != nil {
		log.Fatalf("seed: %v", err)
	}
	server := console.NewServer(deps)
	log.Printf("pvstation listening on %s (data=%s)", cfg.Addr, fs.Root())
	if err := server.Start(cfg.Addr); err != nil {
		fmt.Println(err)
	}
}
