package audit

type Summary struct {
	Total  int
	ByKind map[string]int
}

func (r *Recorder) Summary() (Summary, error) {
	entries, err := r.List(0)
	if err != nil {
		return Summary{}, err
	}
	byKind := make(map[string]int)
	for _, entry := range entries {
		byKind[entry.Kind]++
	}
	return Summary{Total: len(entries), ByKind: byKind}, nil
}
