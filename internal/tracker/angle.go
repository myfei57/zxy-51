package tracker

type Calculator struct {
	MaxAngle float64
}

func NewCalculator(maxAngle float64) Calculator {
	return Calculator{MaxAngle: maxAngle}
}

func (c Calculator) Angle(irradiance float64) float64 {
	if irradiance <= 0 {
		return 0
	}
	if irradiance >= 1000 {
		return c.MaxAngle
	}
	return irradiance / 1000 * c.MaxAngle
}
