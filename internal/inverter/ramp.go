package inverter

type Ramper struct {
	store *Store
}

func NewRamper(store *Store) *Ramper {
	return &Ramper{store: store}
}

func (r *Ramper) Ramp(invID string, target float64) (Inverter, error) {
	item, err := r.store.Get(invID)
	if err != nil {
		return Inverter{}, err
	}
	if target > item.CurrentLimit {
		target = item.CurrentLimit
	}
	item.OutputPower = target
	if err := r.store.Save(item); err != nil {
		return Inverter{}, err
	}
	return item, nil
}

func (r *Ramper) SetLimit(invID string, limit float64) (Inverter, error) {
	item, err := r.store.Get(invID)
	if err != nil {
		return Inverter{}, err
	}
	item.CurrentLimit = limit
	if err := r.store.Save(item); err != nil {
		return Inverter{}, err
	}
	return item, nil
}

func (r *Ramper) Output(invID string) (float64, error) {
	item, err := r.store.Get(invID)
	if err != nil {
		return 0, err
	}
	return item.OutputPower, nil
}
