package yield

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Day struct {
	ID             string
	ArrayID        string
	StringID       string
	Date           string
	ExpectedKWh    float64
	ActualKWh      float64
	SoilingLossKWh float64
	Verdict        string
	CreatedAt      time.Time
}

type Account struct {
	fs        *store.FileStore
	baseline  *Baseline
	estimator *Estimator
	soiling   *Soiling
}

func NewAccount(fs *store.FileStore, baseline *Baseline, estimator *Estimator, soiling *Soiling) *Account {
	return &Account{fs: fs, baseline: baseline, estimator: estimator, soiling: soiling}
}

func (a *Account) RecordDay(arrayID, stringID, date string, actualKWh float64) (Day, error) {
	expected, err := a.estimator.Expected(stringID)
	if err != nil {
		return Day{}, err
	}
	ratio, err := a.soilingRatio(stringID)
	if err != nil {
		return Day{}, err
	}
	day := Day{
		ID:             stringID + "-" + date,
		ArrayID:        arrayID,
		StringID:       stringID,
		Date:           date,
		ExpectedKWh:    expected,
		ActualKWh:      actualKWh,
		SoilingLossKWh: expected * ratio,
		Verdict:        verdictFor(expected, actualKWh),
		CreatedAt:      time.Now().UTC(),
	}
	if err := a.fs.AppendJSONL("yield/"+arrayID+"/days.jsonl", day); err != nil {
		return Day{}, err
	}
	return day, nil
}

func (a *Account) ListDays(arrayID string) ([]Day, error) {
	rows, err := a.fs.ReadJSONL("yield/" + arrayID + "/days.jsonl")
	if err != nil {
		return nil, err
	}
	days := make([]Day, 0, len(rows))
	for _, row := range rows {
		at, _ := row["CreatedAt"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		days = append(days, Day{
			ID:             toString(row["ID"]),
			ArrayID:        toString(row["ArrayID"]),
			StringID:       toString(row["StringID"]),
			Date:           toString(row["Date"]),
			ExpectedKWh:    toFloat(row["ExpectedKWh"]),
			ActualKWh:      toFloat(row["ActualKWh"]),
			SoilingLossKWh: toFloat(row["SoilingLossKWh"]),
			Verdict:        toString(row["Verdict"]),
			CreatedAt:      parsed,
		})
	}
	return days, nil
}

func (a *Account) soilingRatio(stringID string) (float64, error) {
	ratio, err := a.soiling.Read(stringID)
	if err != nil {
		return 0, nil
	}
	return ratio, nil
}

func verdictFor(expected, actual float64) string {
	if expected <= 0 {
		return "unknown"
	}
	if actual < expected*0.9 {
		return "low-yield"
	}
	return "normal"
}

func toString(v any) string {
	text, _ := v.(string)
	return text
}

func toFloat(v any) float64 {
	value, _ := v.(float64)
	return value
}

func toInt(v any) int {
	value, _ := v.(float64)
	return int(value)
}

func (a *Account) Describe(day Day) string {
	return fmt.Sprintf("%s:%s:%s", day.Date, day.StringID, day.Verdict)
}
