package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"pvstation/internal/array"
	"pvstation/internal/inverter"
	"pvstation/internal/ns"
	"pvstation/internal/tracker"
)

type namespaceRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Site string `json:"site"`
}

func (s *Server) handleNamespaceCreate(w http.ResponseWriter, r *http.Request) {
	var req namespaceRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Namespaces.Create(req.ID, req.Name, req.Site)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.deps.Audit.Record("namespace_created", item.ID, item.Name)
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleNamespaceDelete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.deps.Namespaces.Remove(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.deps.Audit.Record("namespace_removed", id, id)
	writeJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

type rowRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Orientation string `json:"orientation"`
	Index       int    `json:"index"`
}

func (s *Server) handleRowAdd(w http.ResponseWriter, r *http.Request) {
	var req rowRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	nsID := chi.URLParam(r, "id")
	row := ns.Row{ID: req.ID, NamespaceID: nsID, Name: req.Name, Orientation: req.Orientation, Index: req.Index}
	if err := s.deps.Rows.AddRow(row); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.deps.Registry.Register(row.ID, nsID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, row)
}

func (s *Server) handleRowLookup(w http.ResponseWriter, r *http.Request) {
	row, err := s.deps.Rows.GetRow(chi.URLParam(r, "id"), chi.URLParam(r, "rowID"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (s *Server) handleRowDelete(w http.ResponseWriter, r *http.Request) {
	nsID := chi.URLParam(r, "id")
	rowID := chi.URLParam(r, "rowID")
	if err := s.deps.Rows.RemoveRow(nsID, rowID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.deps.Registry.Unregister(rowID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": rowID})
}

func (s *Server) handleRowIndex(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Index int `json:"index"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Rows.SetRowIndex(chi.URLParam(r, "id"), chi.URLParam(r, "rowID"), req.Index); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"index": req.Index})
}

func (s *Server) handleRowWind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Exposure float64 `json:"exposure"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Rows.SetWind(chi.URLParam(r, "id"), chi.URLParam(r, "rowID"), req.Exposure); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"exposure": req.Exposure})
}

func (s *Server) handleRefreshWind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Direction string `json:"direction"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Rows.RefreshWind(chi.URLParam(r, "id"), req.Direction); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.deps.Audit.Record("wind_refreshed", chi.URLParam(r, "id"), req.Direction)
	writeJSON(w, http.StatusOK, map[string]string{"direction": req.Direction})
}

type stringRequest struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Port        int     `json:"port"`
	PanelCount  int     `json:"panel_count"`
	PanelRating float64 `json:"panel_rating"`
	Model       string  `json:"model"`
}

type arrayRequest struct {
	ID         string  `json:"id"`
	Namespace  string  `json:"namespace_id"`
	Name       string  `json:"name"`
	RowSpacing float64 `json:"row_spacing"`
	PanelCount int     `json:"panel_count"`
}

func (s *Server) handleArrayCreate(w http.ResponseWriter, r *http.Request) {
	var req arrayRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Arrays.Create(req.ID, req.Namespace, req.Name, req.RowSpacing, req.PanelCount)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleStringAdd(w http.ResponseWriter, r *http.Request) {
	var req stringRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	str := array.String{
		ID:          req.ID,
		ArrayID:     chi.URLParam(r, "id"),
		Name:        req.Name,
		Port:        req.Port,
		PanelCount:  req.PanelCount,
		PanelRating: req.PanelRating,
		Model:       req.Model,
	}
	if err := s.deps.Strings.Add(str); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := s.deps.Baseline.Refresh(str.ID, str.PanelRating); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, str)
}

func (s *Server) handleStringDelete(w http.ResponseWriter, r *http.Request) {
	stringID := chi.URLParam(r, "stringID")
	if err := s.deps.Strings.Remove(stringID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": stringID})
}

func (s *Server) handleArrayReplace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StringID    string  `json:"string_id"`
		PanelCount  int     `json:"panel_count"`
		PanelRating float64 `json:"panel_rating"`
		Model       string  `json:"model"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	str, err := s.deps.Replacer.Replace(req.StringID, req.PanelCount, req.PanelRating, req.Model)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.deps.Audit.Record("string_replaced", str.ID, str.Model)
	writeJSON(w, http.StatusOK, str)
}

func (s *Server) handleArrayRewire(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Port     int    `json:"port"`
		StringID string `json:"string_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Wiring.Rewire(chi.URLParam(r, "id"), req.Port, req.StringID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"port": req.Port, "string_id": req.StringID})
}

func (s *Server) handleArraySpacing(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RowSpacing float64 `json:"row_spacing"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Spacing.SetRowSpacing(chi.URLParam(r, "id"), req.RowSpacing)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

type trackerRequest struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	RowID     string  `json:"row_id"`
	BaseAngle float64 `json:"base_angle"`
}

func (s *Server) handleTrackerAdd(w http.ResponseWriter, r *http.Request) {
	var req trackerRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item := tracker.Tracker{ID: req.ID, ArrayID: chi.URLParam(r, "id"), RowID: req.RowID, Name: req.Name, BaseAngle: req.BaseAngle}
	if err := s.deps.Trackers.Add(item); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

type inverterRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Server) handleInverterAdd(w http.ResponseWriter, r *http.Request) {
	var req inverterRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item := inverter.Inverter{ID: req.ID, ArrayID: chi.URLParam(r, "id"), Name: req.Name, Band: "low", BandSeq: 0}
	if err := s.deps.Inverters.Add(item); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleTrackerBase(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BaseAngle float64 `json:"base_angle"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Trackers.SetBaseAngle(chi.URLParam(r, "id"), req.BaseAngle)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleTrackerRestore(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Persister.RestoreTracker(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleTrackerLock(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Locker.Lock(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleTrackerUnlock(w http.ResponseWriter, r *http.Request) {
	item, err := s.deps.Locker.Unlock(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleLockerCheck(w http.ResponseWriter, r *http.Request) {
	locked, err := s.deps.Locker.IsLocked(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"locked": locked})
}

func (s *Server) handleTrackerStow(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NamespaceID string `json:"namespace_id"`
		WindDir     string `json:"wind_direction"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	locked, err := s.deps.Stower.Stow(req.NamespaceID, req.WindDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.deps.Audit.Record("stow_executed", req.NamespaceID, req.WindDir)
	writeJSON(w, http.StatusOK, map[string]any{"locked": locked})
}

func (s *Server) handleInverterBand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Seq  int    `json:"seq"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.MPPT.Switch(chi.URLParam(r, "id"), inverter.Band{Name: req.Name, Seq: req.Seq})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleInverterRamp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target float64 `json:"target"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Ramper.Ramp(chi.URLParam(r, "id"), req.Target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleInverterLimit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Limit  float64 `json:"limit"`
		Target float64 `json:"target"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Limiter.ApplyLimit(chi.URLParam(r, "id"), req.Limit, req.Target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleInverterColdStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PanelID string `json:"panel_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.ColdStart.Apply(chi.URLParam(r, "id"), req.PanelID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleIrradReading(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID    string  `json:"array_id"`
		Irradiance float64 `json:"irradiance"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	reading, err := s.deps.Sampler.Record(req.ArrayID, req.Irradiance)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, reading)
}

func (s *Server) handleIrradSample(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID    string  `json:"array_id"`
		TrackerID  string  `json:"tracker_id"`
		Irradiance float64 `json:"irradiance"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Persister.ApplyAndMove(req.ArrayID, req.TrackerID, req.Irradiance)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleIrradBand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InverterID string  `json:"inverter_id"`
		ArrayID    string  `json:"array_id"`
		Irradiance float64 `json:"irradiance"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	band, err := s.deps.Bands.Apply(req.InverterID, req.ArrayID, req.Irradiance)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"band": band, "label": s.deps.Bands.Describe(band)})
}

func (s *Server) handleTempSample(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PanelID string  `json:"panel_id"`
		Celsius float64 `json:"celsius"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Sensor.Sample(req.PanelID, req.Celsius); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (s *Server) handleTempPanelRead(w http.ResponseWriter, r *http.Request) {
	value, err := s.deps.Sensor.Read(r.URL.Query().Get("panel"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"celsius": value})
}

func (s *Server) handleRegistryLookup(w http.ResponseWriter, r *http.Request) {
	nsID, err := s.deps.Registry.Lookup(chi.URLParam(r, "rowID"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"namespace": nsID})
}

func (s *Server) handleRegistryRows(w http.ResponseWriter, r *http.Request) {
	rows, err := s.deps.Registry.RowsIn(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handlePlanCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StringID string `json:"string_id"`
		ArrayID  string `json:"array_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	plan, err := s.deps.Planner.Next(req.StringID, req.ArrayID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, plan)
}

func (s *Server) handleCleanupWash(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID  string `json:"array_id"`
		StringID string `json:"string_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	plan, rec, err := s.deps.Washer.Wash(req.ArrayID, req.StringID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.deps.Audit.Record("panel_washed", req.StringID, req.ArrayID)
	writeJSON(w, http.StatusOK, map[string]any{"plan": plan, "record": rec})
}

func (s *Server) handleCleanupRecord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID  string  `json:"array_id"`
		StringID string  `json:"string_id"`
		Cost     float64 `json:"water_cost"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rec := s.deps.Records.NewRecord(req.ArrayID, req.StringID, req.Cost)
	if err := s.deps.Records.Apply(rec, s.deps.Soiling); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (s *Server) handleBaselineSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StringID string  `json:"string_id"`
		Rating   float64 `json:"rating"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Baseline.Refresh(req.StringID, req.Rating); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func (s *Server) handleSoilingRecord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StringID string  `json:"string_id"`
		Ratio    float64 `json:"ratio"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Soiling.Record(req.StringID, req.Ratio); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func (s *Server) handleYieldRecord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID   string  `json:"array_id"`
		StringID  string  `json:"string_id"`
		Date      string  `json:"date"`
		ActualKWh float64 `json:"actual_kwh"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	day, err := s.deps.Account.RecordDay(req.ArrayID, req.StringID, req.Date, req.ActualKWh)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if day.Verdict == "low-yield" {
		_, _ = s.deps.Alarms.Raise("warning", day.StringID, s.deps.Account.Describe(day))
	}
	writeJSON(w, http.StatusCreated, day)
}

func (s *Server) handleYieldFault(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID string `json:"array_id"`
		Port    int    `json:"port"`
		Kind    string `json:"kind"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	fault, err := s.deps.Faults.Attribute(req.ArrayID, req.Port, req.Kind)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, fault)
}

func (s *Server) handleYieldLoss(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID     string  `json:"array_id"`
		StringID    string  `json:"string_id"`
		Date        string  `json:"date"`
		ExpectedKWh float64 `json:"expected_kwh"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	loss, err := s.deps.Loss.ComputeDay(req.ArrayID, req.StringID, req.Date, req.ExpectedKWh)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"loss_kwh": loss})
}

func (s *Server) handleGridContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID string  `json:"array_id"`
		CapKWh  float64 `json:"cap_kwh"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	contract, err := s.deps.Limiter.LimitExports(req.ArrayID, req.CapKWh)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, contract)
}

func (s *Server) handleGridExport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InverterID string  `json:"inverter_id"`
		Power      float64 `json:"power"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	record, err := s.deps.Exports.Record(req.InverterID, req.Power)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

func (s *Server) handleQuotaAllocate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID string  `json:"array_id"`
		Month   string  `json:"month"`
		KWh     float64 `json:"kwh"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Quotas.Allocate(req.ArrayID, req.Month, req.KWh)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleQuotaUse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID string  `json:"array_id"`
		Month   string  `json:"month"`
		KWh     float64 `json:"kwh"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Quotas.Use(req.ArrayID, req.Month, req.KWh)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleQuotaPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID string  `json:"array_id"`
		Month   string  `json:"month"`
		Delta   float64 `json:"delta"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Ledger.Post(req.ArrayID, req.Month, req.Delta)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleQuotaReconcile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArrayID string `json:"array_id"`
		Month   string `json:"month"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := s.deps.Reconciler.Reconcile(req.ArrayID, req.Month)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleAuditRecord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind    string `json:"kind"`
		Subject string `json:"subject"`
		Detail  string `json:"detail"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	entry, err := s.deps.Audit.Record(req.Kind, req.Subject, req.Detail)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

func (s *Server) handleAlarmRaise(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Level   string `json:"level"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	alarm, err := s.deps.Alarms.Raise(req.Level, req.Subject, req.Message)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, alarm)
}

func (s *Server) handleAlarmResolve(w http.ResponseWriter, r *http.Request) {
	alarm, err := s.deps.Alarms.Resolve(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, alarm)
}
