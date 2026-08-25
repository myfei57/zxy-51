package console

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleNamespacesList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Namespaces.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleNamespaceGet(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Namespaces.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleRowsList(w http.ResponseWriter, r *http.Request) {
	rows, err := s.deps.Rows.ListRows(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleArraysList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Arrays.List(r.URL.Query().Get("namespace"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleArrayGet(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Arrays.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleStringsList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Strings.List(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleStringGet(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Strings.Get(chi.URLParam(r, "stringID"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleShadowLimit(w http.ResponseWriter, r *http.Request) {
	limit, err := s.deps.Shadow.Limit(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"stop_angle": limit})
}

func (s *Server) handleTrackersList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Trackers.List(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleInvertersList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Inverters.List(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleMappingGet(w http.ResponseWriter, r *http.Request) {
	mapping, err := s.deps.Wiring.SnapshotMapping(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, mapping)
}

func (s *Server) handleTrackerGet(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Trackers.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleTrackerAngle(w http.ResponseWriter, r *http.Request) {
	irr, err := strconv.ParseFloat(r.URL.Query().Get("irr"), 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "irr is required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"angle": s.deps.Calculator.Angle(irr)})
}

func (s *Server) handleInverterGet(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Inverters.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleInverterOutput(w http.ResponseWriter, r *http.Request) {
	power, err := s.deps.Ramper.Output(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"output_kw": power})
}

func (s *Server) handleIrradLast(w http.ResponseWriter, r *http.Request) {
	reading, err := s.deps.Irrad.Last(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reading)
}

func (s *Server) handleIrradReadings(w http.ResponseWriter, r *http.Request) {
	readings, err := s.deps.Irrad.List(r.URL.Query().Get("array"), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, readings)
}

func (s *Server) handleIrradCommitted(w http.ResponseWriter, r *http.Request) {
	band, err := s.deps.Bands.Committed(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": band.Name, "seq": band.Seq, "label": s.deps.Bands.Describe(band)})
}

func (s *Server) handleTempLast(w http.ResponseWriter, r *http.Request) {
	reading, err := s.deps.TempStore.Last(r.URL.Query().Get("panel"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reading)
}

func (s *Server) handlePlansList(w http.ResponseWriter, r *http.Request) {
	plans, err := s.deps.Planner.List(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (s *Server) handleRecordsList(w http.ResponseWriter, r *http.Request) {
	records, err := s.deps.Records.List(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handleBaselineGet(w http.ResponseWriter, r *http.Request) {
	stringID := r.URL.Query().Get("string_id")
	expected, err := s.deps.Estimator.Expected(stringID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	rating, err := s.deps.Estimator.Rating(stringID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"rating": rating, "expected_kwh": expected})
}

func (s *Server) handleSoilingRead(w http.ResponseWriter, r *http.Request) {
	ratio, err := s.deps.Soiling.Read(r.URL.Query().Get("string_id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"soiling": ratio})
}

func (s *Server) handleYieldDays(w http.ResponseWriter, r *http.Request) {
	days, err := s.deps.Account.ListDays(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, days)
}

func (s *Server) handleYieldFaults(w http.ResponseWriter, r *http.Request) {
	faults, err := s.deps.Faults.List(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, faults)
}

func (s *Server) handleYieldReport(w http.ResponseWriter, r *http.Request) {
	report, err := s.deps.Loss.Report(r.URL.Query().Get("array"), r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleGridContractGet(w http.ResponseWriter, r *http.Request) {
	contract, err := s.deps.Contracts.Get(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, contract)
}

func (s *Server) handleGridLimit(w http.ResponseWriter, r *http.Request) {
	limit, err := s.deps.Limiter.CurrentLimit(r.URL.Query().Get("inverter"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"limit_kw": limit})
}

func (s *Server) handleGridExports(w http.ResponseWriter, r *http.Request) {
	records, err := s.deps.Exports.Recent(r.URL.Query().Get("inverter"), 20)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handleQuotaList(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Quotas.List(r.URL.Query().Get("array"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleQuotaBalance(w http.ResponseWriter, r *http.Request) {
	balance, err := s.deps.Ledger.Balance(r.URL.Query().Get("array"), r.URL.Query().Get("month"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"balance_kwh": balance})
}

func (s *Server) handleAuditList(w http.ResponseWriter, r *http.Request) {
	entries, err := s.deps.Audit.List(100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *Server) handleAuditSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.deps.Audit.Summary()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleAlarmsList(w http.ResponseWriter, r *http.Request) {
	alarms, err := s.deps.Alarms.List(100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, alarms)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	namespaces, err := s.deps.Namespaces.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	arrays, err := s.deps.Arrays.List("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	trackers, err := s.deps.Trackers.List("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	inverters, err := s.deps.Inverters.List("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	stringsList, err := s.deps.Strings.List("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"namespaces": namespaces,
		"arrays":     arrays,
		"strings":    stringsList,
		"trackers":   trackers,
		"inverters":  inverters,
		"data_root":  s.deps.FS.Root(),
		"pages":      s.pages.List(),
	})
}
