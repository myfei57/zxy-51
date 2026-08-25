package yield

import (
	"fmt"
	"time"

	"pvstation/internal/array"
	"pvstation/internal/store"
)

type Fault struct {
	ID        string
	ArrayID   string
	StringID  string
	Port      int
	Kind      string
	Message   string
	CreatedAt time.Time
}

type FaultStore struct {
	fs      *store.FileStore
	strings *array.StringStore
	byArray map[string]map[int]string
}

func NewFaultStore(fs *store.FileStore, strings *array.StringStore) *FaultStore {
	return &FaultStore{fs: fs, strings: strings, byArray: make(map[string]map[int]string)}
}

func (s *FaultStore) Attribute(arrayID string, port int, kind string) (Fault, error) {
	str, err := s.lookup(arrayID, port)
	if err != nil {
		return Fault{}, err
	}
	fault := Fault{
		ID:        fmt.Sprintf("%s-%s-%d-%s", arrayID, str.ID, port, kind),
		ArrayID:   arrayID,
		StringID:  str.ID,
		Port:      port,
		Kind:      kind,
		Message:   "yield anomaly attributed to string " + str.ID,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.fs.AppendJSONL("yield/"+arrayID+"/faults.jsonl", fault); err != nil {
		return Fault{}, err
	}
	return fault, nil
}

func (s *FaultStore) lookup(arrayID string, port int) (array.String, error) {
	mapping, ok := s.byArray[arrayID]
	if !ok {
		var err error
		mapping, err = s.strings.Mapping(arrayID)
		if err != nil {
			return array.String{}, err
		}
		s.byArray[arrayID] = mapping
	}
	id, ok := mapping[port]
	if !ok {
		return array.String{}, fmt.Errorf("array %s has no string on port %d", arrayID, port)
	}
	return s.strings.Get(id)
}

func (s *FaultStore) List(arrayID string) ([]Fault, error) {
	rows, err := s.fs.ReadJSONL("yield/" + arrayID + "/faults.jsonl")
	if err != nil {
		return nil, err
	}
	faults := make([]Fault, 0, len(rows))
	for _, row := range rows {
		at, _ := row["CreatedAt"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		faults = append(faults, Fault{
			ID:        toString(row["ID"]),
			ArrayID:   toString(row["ArrayID"]),
			StringID:  toString(row["StringID"]),
			Port:      toInt(row["Port"]),
			Kind:      toString(row["Kind"]),
			Message:   toString(row["Message"]),
			CreatedAt: parsed,
		})
	}
	return faults, nil
}
