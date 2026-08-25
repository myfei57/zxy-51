package cleanup

type Washer struct {
	records *RecordStore
	planner *Planner
}

func NewWasher(records *RecordStore, planner *Planner) *Washer {
	return &Washer{records: records, planner: planner}
}

func (w *Washer) Wash(arrayID, stringID string) (Plan, Record, error) {
	rec := w.records.NewRecord(arrayID, stringID, 0)
	if err := w.records.Add(rec); err != nil {
		return Plan{}, Record{}, err
	}
	plan, err := w.planner.Wash(stringID, arrayID)
	if err != nil {
		return Plan{}, Record{}, err
	}
	return plan, rec, nil
}
