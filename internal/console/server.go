package console

import (
	"net/http"

	"pvstation/internal/array"
	"pvstation/internal/audit"
	"pvstation/internal/cleanup"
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

type Deps struct {
	FS         *store.FileStore
	Namespaces *ns.Manager
	Rows       *ns.RowStore
	Registry   *ns.Registry
	Arrays     *array.Manager
	Strings    *array.StringStore
	Replacer   *array.Replacer
	Spacing    *array.Spacing
	Wiring     *array.Wiring
	Trackers   *tracker.Store
	Calculator tracker.Calculator
	Mover      *tracker.Mover
	Stower     *tracker.Stower
	Locker     *tracker.Locker
	Shadow     *tracker.Shadow
	Irrad      *irrad.Store
	Sampler    *irrad.Sampler
	Bands      *irrad.BandManager
	Persister  *irrad.Persister
	Inverters  *inverter.Store
	MPPT       *inverter.MPPT
	Ramper     *inverter.Ramper
	ColdStart  *inverter.ColdStart
	TempStore  *temp.Store
	Sensor     *temp.Sensor
	Records    *cleanup.RecordStore
	Planner    *cleanup.Planner
	Washer     *cleanup.Washer
	Baseline   *yield.Baseline
	Estimator  *yield.Estimator
	Soiling    *yield.Soiling
	Account    *yield.Account
	Faults     *yield.FaultStore
	Loss       *yield.Loss
	Contracts  *grid.ContractStore
	Limiter    *grid.Limiter
	Exports    *grid.Export
	Quotas     *quota.Manager
	Ledger     *quota.Ledger
	Reconciler *quota.Reconciler
	Audit      *audit.Recorder
	Alarms     *audit.AlarmStore
	WebRoot    string
}

type Server struct {
	deps  Deps
	pages *PageServer
}

func NewServer(deps Deps) *Server {
	return &Server{deps: deps, pages: NewPageServer(deps.WebRoot)}
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.Router())
}
