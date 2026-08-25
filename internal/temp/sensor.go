package temp

type Sensor struct {
	panels *Panel
}

func NewSensor(panels *Panel) *Sensor {
	return &Sensor{panels: panels}
}

func (s *Sensor) Sample(panelID string, celsius float64) error {
	return s.panels.Sample(panelID, celsius)
}

func (s *Sensor) Read(panelID string) (float64, error) {
	return s.panels.Read(panelID)
}

func (s *Sensor) Settled(panelID string, windowMinutes int) (float64, error) {
	return s.panels.Settled(panelID, windowMinutes)
}
