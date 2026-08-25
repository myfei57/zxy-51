package cleanup

import (
	"math"
	"time"

	"pvstation/internal/store"
)

type SoilingSource interface {
	Read(stringID string) (float64, error)
	Write(stringID string, ratio float64) error
	Reset(stringID string) error
}

type Plan struct {
	ID            string
	ArrayID       string
	StringID      string
	NextWashAt    time.Time
	DaysUntilNext int
	Soiling       float64
	CreatedAt     time.Time
}

type Planner struct {
	fs           *store.FileStore
	soiling      SoilingSource
	intervalDays int
}

func NewPlanner(fs *store.FileStore, soiling SoilingSource, intervalDays int) *Planner {
	return &Planner{fs: fs, soiling: soiling, intervalDays: intervalDays}
}

func (p *Planner) Next(stringID, arrayID string) (Plan, error) {
	ratio, err := p.soiling.Read(stringID)
	if err != nil {
		return Plan{}, err
	}
	days := p.intervalDays - p.daysFor(ratio)
	if days < 1 {
		days = 1
	}
	plan := Plan{
		ID:            stringID + "-" + time.Now().UTC().Format("20060102"),
		ArrayID:       arrayID,
		StringID:      stringID,
		NextWashAt:    time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour),
		DaysUntilNext: days,
		Soiling:       ratio,
		CreatedAt:     time.Now().UTC(),
	}
	if err := p.fs.AppendJSONL("cleanup/"+arrayID+"/plans.jsonl", plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func (p *Planner) Wash(stringID, arrayID string) (Plan, error) {
	// Reset soiling first: the post-wash plan must be based on the cleaned
	// state (soiling 0), not the pre-wash reading. Doing Next before Reset
	// schedules the next wash using the very dirt we just washed off.
	if err := p.soiling.Reset(stringID); err != nil {
		return Plan{}, err
	}
	return p.Next(stringID, arrayID)
}

func (p *Planner) List(arrayID string) ([]Plan, error) {
	rows, err := p.fs.ReadJSONL("cleanup/" + arrayID + "/plans.jsonl")
	if err != nil {
		return nil, err
	}
	plans := make([]Plan, 0, len(rows))
	for _, row := range rows {
		next, _ := row["NextWashAt"].(string)
		parsed, _ := time.Parse(time.RFC3339, next)
		created, _ := row["CreatedAt"].(string)
		createdAt, _ := time.Parse(time.RFC3339, created)
		plans = append(plans, Plan{
			ID:            toString(row["ID"]),
			ArrayID:       toString(row["ArrayID"]),
			StringID:      toString(row["StringID"]),
			NextWashAt:    parsed,
			DaysUntilNext: toInt(row["DaysUntilNext"]),
			Soiling:       toFloat(row["Soiling"]),
			CreatedAt:     createdAt,
		})
	}
	return plans, nil
}

func (p *Planner) daysFor(ratio float64) int {
	return int(math.Ceil(ratio * float64(p.intervalDays)))
}

func toInt(v any) int {
	value, _ := v.(float64)
	return int(value)
}
