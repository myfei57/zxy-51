package array

import (
	"fmt"
	"sort"
	"time"

	"pvstation/internal/store"
)

type String struct {
	ID          string
	ArrayID     string
	Name        string
	Port        int
	PanelCount  int
	PanelRating float64
	Model       string
	CreatedAt   time.Time
}

type StringStore struct {
	fs      *store.FileStore
	mapping map[string]map[int]string
}

func NewStringStore(fs *store.FileStore) *StringStore {
	return &StringStore{fs: fs, mapping: make(map[string]map[int]string)}
}

func (s *StringStore) Add(str String) error {
	if str.ID == "" || str.ArrayID == "" {
		return fmt.Errorf("string id and array are required")
	}
	if err := s.fs.WriteJSON("arrays/"+str.ArrayID+"/strings/"+str.ID+".json", str); err != nil {
		return err
	}
	return s.bindPort(str.ArrayID, str.Port, str.ID)
}

func (s *StringStore) Get(id string) (String, error) {
	strings, err := s.all()
	if err != nil {
		return String{}, err
	}
	for _, str := range strings {
		if str.ID == id {
			return str, nil
		}
	}
	return String{}, fmt.Errorf("string %s not found", id)
}

func (s *StringStore) Save(str String) error {
	return s.fs.WriteJSON("arrays/"+str.ArrayID+"/strings/"+str.ID+".json", str)
}

func (s *StringStore) List(arrayID string) ([]String, error) {
	strings, err := s.all()
	if err != nil {
		return nil, err
	}
	kept := strings[:0]
	for _, str := range strings {
		if arrayID == "" || str.ArrayID == arrayID {
			kept = append(kept, str)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Port < kept[j].Port })
	return kept, nil
}

func (s *StringStore) Remove(id string) error {
	str, err := s.Get(id)
	if err != nil {
		return err
	}
	if err := s.fs.Remove("arrays/" + str.ArrayID + "/strings/" + id + ".json"); err != nil {
		return err
	}
	return s.unbindPort(str.ArrayID, str.Port)
}

func (s *StringStore) Mapping(arrayID string) (map[int]string, error) {
	if cached, ok := s.mapping[arrayID]; ok {
		return cached, nil
	}
	var mapping map[int]string
	if err := s.fs.ReadJSON("arrays/"+arrayID+"/mapping.json", &mapping); err != nil {
		mapping = make(map[int]string)
	}
	if mapping == nil {
		mapping = make(map[int]string)
	}
	s.mapping[arrayID] = mapping
	return mapping, nil
}

func (s *StringStore) StringByPort(arrayID string, port int) (String, error) {
	mapping, err := s.Mapping(arrayID)
	if err != nil {
		return String{}, err
	}
	id, ok := mapping[port]
	if !ok {
		return String{}, fmt.Errorf("array %s has no string on port %d", arrayID, port)
	}
	return s.Get(id)
}

func (s *StringStore) bindPort(arrayID string, port int, id string) error {
	mapping, err := s.Mapping(arrayID)
	if err != nil {
		return err
	}
	mapping[port] = id
	return s.fs.WriteJSON("arrays/"+arrayID+"/mapping.json", mapping)
}

func (s *StringStore) unbindPort(arrayID string, port int) error {
	mapping, err := s.Mapping(arrayID)
	if err != nil {
		return err
	}
	delete(mapping, port)
	return s.fs.WriteJSON("arrays/"+arrayID+"/mapping.json", mapping)
}

func (s *StringStore) all() ([]String, error) {
	ids, err := s.fs.ListDirs("arrays")
	if err != nil {
		return nil, err
	}
	items := make([]String, 0)
	for _, arrayID := range ids {
		stringIDs, err := s.fs.List("arrays/" + arrayID + "/strings")
		if err != nil {
			return nil, err
		}
		for _, stringID := range stringIDs {
			var str String
			if err := s.fs.ReadJSON("arrays/"+arrayID+"/strings/"+stringID+".json", &str); err != nil {
				return nil, err
			}
			items = append(items, str)
		}
	}
	return items, nil
}
