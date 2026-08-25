package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Router() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", s.handleHealthz)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/arrays", http.StatusFound)
	})
	r.Get("/arrays", s.handlePage("arrays"))
	r.Get("/trackers", s.handlePage("trackers"))
	r.Get("/yield", s.handlePage("yield"))
	r.Get("/alarms", s.handlePage("alarms"))

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/namespaces", s.handleNamespacesList)
		api.Post("/namespaces", s.handleNamespaceCreate)
		api.Get("/namespaces/{id}", s.handleNamespaceGet)
		api.Delete("/namespaces/{id}", s.handleNamespaceDelete)
		api.Get("/namespaces/{id}/registry-rows", s.handleRegistryRows)
		api.Get("/namespaces/{id}/rows", s.handleRowsList)
		api.Post("/namespaces/{id}/rows", s.handleRowAdd)
		api.Get("/namespaces/{id}/rows/{rowID}", s.handleRowLookup)
		api.Delete("/namespaces/{id}/rows/{rowID}", s.handleRowDelete)
		api.Post("/namespaces/{id}/rows/{rowID}/index", s.handleRowIndex)
		api.Post("/namespaces/{id}/rows/{rowID}/wind", s.handleRowWind)
		api.Post("/namespaces/{id}/refresh-wind", s.handleRefreshWind)
		api.Get("/rows/{rowID}/namespace", s.handleRegistryLookup)

		api.Get("/arrays", s.handleArraysList)
		api.Post("/arrays", s.handleArrayCreate)
		api.Get("/arrays/{id}", s.handleArrayGet)
		api.Get("/arrays/{id}/strings", s.handleStringsList)
		api.Get("/arrays/{id}/strings/{stringID}", s.handleStringGet)
		api.Post("/arrays/{id}/strings", s.handleStringAdd)
		api.Delete("/arrays/{id}/strings/{stringID}", s.handleStringDelete)
		api.Post("/arrays/{id}/replace", s.handleArrayReplace)
		api.Post("/arrays/{id}/rewire", s.handleArrayRewire)
		api.Post("/arrays/{id}/spacing", s.handleArraySpacing)
		api.Get("/arrays/{id}/shadow", s.handleShadowLimit)
		api.Get("/arrays/{id}/trackers", s.handleTrackersList)
		api.Post("/arrays/{id}/trackers", s.handleTrackerAdd)
		api.Get("/arrays/{id}/inverters", s.handleInvertersList)
		api.Post("/arrays/{id}/inverters", s.handleInverterAdd)
		api.Get("/arrays/{id}/mapping", s.handleMappingGet)

		api.Get("/trackers/{id}", s.handleTrackerGet)
		api.Post("/trackers/{id}/base", s.handleTrackerBase)
		api.Post("/trackers/{id}/restore", s.handleTrackerRestore)
		api.Post("/trackers/{id}/lock", s.handleTrackerLock)
		api.Post("/trackers/{id}/unlock", s.handleTrackerUnlock)
		api.Get("/trackers/{id}/locked", s.handleLockerCheck)
		api.Post("/trackers/stow", s.handleTrackerStow)
		api.Get("/trackers/angle", s.handleTrackerAngle)

		api.Get("/inverters/{id}", s.handleInverterGet)
		api.Get("/inverters/{id}/output", s.handleInverterOutput)
		api.Post("/inverters/{id}/band", s.handleInverterBand)
		api.Post("/inverters/{id}/ramp", s.handleInverterRamp)
		api.Post("/inverters/{id}/limit", s.handleInverterLimit)
		api.Post("/inverters/{id}/coldstart", s.handleInverterColdStart)

		api.Get("/irrad/last", s.handleIrradLast)
		api.Get("/irrad/readings", s.handleIrradReadings)
		api.Post("/irrad/reading", s.handleIrradReading)
		api.Post("/irrad/sample", s.handleIrradSample)
		api.Post("/irrad/band", s.handleIrradBand)
		api.Get("/irrad/committed", s.handleIrradCommitted)

		api.Post("/temp/sample", s.handleTempSample)
		api.Get("/temp/last", s.handleTempLast)
		api.Get("/temp/panel", s.handleTempPanelRead)

		api.Get("/cleanup/plans", s.handlePlansList)
		api.Post("/cleanup/plan", s.handlePlanCreate)
		api.Post("/cleanup/wash", s.handleCleanupWash)
		api.Post("/cleanup/record", s.handleCleanupRecord)
		api.Get("/cleanup/records", s.handleRecordsList)

		api.Get("/yield/baseline", s.handleBaselineGet)
		api.Post("/yield/baseline", s.handleBaselineSet)
		api.Post("/yield/soiling", s.handleSoilingRecord)
		api.Get("/yield/soiling", s.handleSoilingRead)
		api.Post("/yield/record", s.handleYieldRecord)
		api.Get("/yield/days", s.handleYieldDays)
		api.Post("/yield/fault", s.handleYieldFault)
		api.Get("/yield/faults", s.handleYieldFaults)
		api.Post("/yield/loss", s.handleYieldLoss)
		api.Get("/yield/report", s.handleYieldReport)

		api.Post("/grid/contract", s.handleGridContract)
		api.Get("/grid/contract", s.handleGridContractGet)
		api.Get("/grid/limit", s.handleGridLimit)
		api.Post("/grid/export", s.handleGridExport)
		api.Get("/grid/exports", s.handleGridExports)

		api.Post("/quota/allocate", s.handleQuotaAllocate)
		api.Post("/quota/use", s.handleQuotaUse)
		api.Post("/quota/post", s.handleQuotaPost)
		api.Get("/quota", s.handleQuotaList)
		api.Get("/quota/balance", s.handleQuotaBalance)
		api.Post("/quota/reconcile", s.handleQuotaReconcile)

		api.Get("/audit", s.handleAuditList)
		api.Get("/audit/summary", s.handleAuditSummary)
		api.Post("/audit", s.handleAuditRecord)
		api.Get("/alarms", s.handleAlarmsList)
		api.Post("/alarms", s.handleAlarmRaise)
		api.Post("/alarms/{id}/resolve", s.handleAlarmResolve)

		api.Get("/state", s.handleState)
	})
	return r
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "pvstation"})
}

func (s *Server) handlePage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.pages.Serve(w, r, name)
	}
}
