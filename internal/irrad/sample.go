package irrad

type Sampler struct {
	store *Store
}

func NewSampler(store *Store) *Sampler {
	return &Sampler{store: store}
}

func (s *Sampler) Record(arrayID string, wm2 float64) (Reading, error) {
	return s.store.Save(Reading{ArrayID: arrayID, Irradiance: wm2})
}
