package yield

type Estimator struct {
	baseline *Baseline
}

func NewEstimator(baseline *Baseline) *Estimator {
	return &Estimator{baseline: baseline}
}

func (e *Estimator) Expected(stringID string) (float64, error) {
	return e.baseline.Get(stringID)
}

func (e *Estimator) Rating(stringID string) (float64, error) {
	return e.baseline.rating(stringID)
}
