package ns

import (
	"fmt"
	"math"
	"sort"
	"time"

	"pvstation/internal/store"
)

type Row struct {
	ID           string
	NamespaceID  string
	Name         string
	Orientation  string
	WindExposure float64
	Index        int
	CreatedAt    time.Time
}

type RowStore struct {
	fs *store.FileStore
}

func NewRowStore(fs *store.FileStore) *RowStore {
	return &RowStore{fs: fs}
}

func (s *RowStore) AddRow(row Row) error {
	if row.ID == "" || row.NamespaceID == "" {
		return fmt.Errorf("row id and namespace are required")
	}
	rows, err := s.ListRows(row.NamespaceID)
	if err != nil {
		return err
	}
	row.CreatedAt = time.Now().UTC()
	rows = append(rows, row)
	return s.writeRows(row.NamespaceID, rows)
}

func (s *RowStore) GetRow(nsID, rowID string) (Row, error) {
	rows, err := s.ListRows(nsID)
	if err != nil {
		return Row{}, err
	}
	for _, row := range rows {
		if row.ID == rowID {
			return row, nil
		}
	}
	return Row{}, fmt.Errorf("row %s not found in namespace %s", rowID, nsID)
}

func (s *RowStore) ListRows(nsID string) ([]Row, error) {
	var rows []Row
	if err := s.fs.ReadJSON("ns/"+nsID+"/rows.json", &rows); err != nil {
		return nil, nil
	}
	return rows, nil
}

func (s *RowStore) SetRowIndex(nsID, rowID string, index int) error {
	rows, err := s.ListRows(nsID)
	if err != nil {
		return err
	}
	updated := false
	for i := range rows {
		if rows[i].ID == rowID {
			rows[i].Index = index
			updated = true
			break
		}
	}
	if !updated {
		return fmt.Errorf("row %s not found", rowID)
	}
	return s.writeRows(nsID, rows)
}

func (s *RowStore) SetWind(nsID, rowID string, exposure float64) error {
	rows, err := s.ListRows(nsID)
	if err != nil {
		return err
	}
	updated := false
	for i := range rows {
		if rows[i].ID == rowID {
			rows[i].WindExposure = exposure
			updated = true
			break
		}
	}
	if !updated {
		return fmt.Errorf("row %s not found", rowID)
	}
	return s.writeRows(nsID, rows)
}

func (s *RowStore) RefreshWind(nsID, windDir string) error {
	rows, err := s.ListRows(nsID)
	if err != nil {
		return err
	}
	for i := range rows {
		rows[i].WindExposure = windScore(rows[i].Orientation, windDir)
	}
	return s.writeRows(nsID, rows)
}

func (s *RowStore) OrderForWind(nsID string) ([]Row, error) {
	rows, err := s.ListRows(nsID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].WindExposure == rows[j].WindExposure {
			return rows[i].Index < rows[j].Index
		}
		return rows[i].WindExposure > rows[j].WindExposure
	})
	return rows, nil
}

func (s *RowStore) RemoveRow(nsID, rowID string) error {
	rows, err := s.ListRows(nsID)
	if err != nil {
		return err
	}
	kept := rows[:0]
	for _, row := range rows {
		if row.ID != rowID {
			kept = append(kept, row)
		}
	}
	return s.writeRows(nsID, kept)
}

func (s *RowStore) writeRows(nsID string, rows []Row) error {
	return s.fs.WriteJSON("ns/"+nsID+"/rows.json", rows)
}

func windScore(orientation, windDir string) float64 {
	if orientation == "" {
		return 0
	}
	if orientation == windDir {
		return 1
	}
	if adjacent(orientation, windDir) {
		return 0.6
	}
	return 0.2
}

func adjacent(a, b string) bool {
	directions := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	indexA := -1
	indexB := -1
	for i, d := range directions {
		if d == a {
			indexA = i
		}
		if d == b {
			indexB = i
		}
	}
	if indexA < 0 || indexB < 0 {
		return false
	}
	diff := int(math.Abs(float64(indexA - indexB)))
	return diff == 1 || diff == len(directions)-1
}
