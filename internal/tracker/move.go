package tracker

import (
	"errors"
	"time"

	"pvstation/internal/store"
)

var ErrNotDurable = errors.New("move must reference a persisted irradiance reading")

type angleRecord struct {
	Angle     float64
	ReadingID string
	At        time.Time
}

type Mover struct {
	store  *Store
	fs     *store.FileStore
	mirror map[string][]angleRecord
}

func NewMover(store *Store, fs *store.FileStore) *Mover {
	return &Mover{store: store, fs: fs, mirror: make(map[string][]angleRecord)}
}

func (m *Mover) Move(id string, angle float64, readingID string) (Tracker, error) {
	if readingID == "" {
		return Tracker{}, ErrNotDurable
	}
	item, err := m.store.Get(id)
	if err != nil {
		return Tracker{}, err
	}
	item.Angle = angle
	item.Locked = false
	item.UpdatedAt = time.Now().UTC()
	if err := m.store.Save(item); err != nil {
		return Tracker{}, err
	}
	if err := m.recordMove(id, angle, readingID); err != nil {
		return Tracker{}, err
	}
	return item, nil
}

func (m *Mover) recordMove(id string, angle float64, readingID string) error {
	record := angleRecord{Angle: angle, ReadingID: readingID, At: time.Now().UTC()}
	m.mirror[id] = append(m.mirror[id], record)
	return m.fs.AppendJSONL("trackers/"+id+"/angles.jsonl", record)
}

func (m *Mover) Restore(id string) (Tracker, error) {
	item, err := m.store.Get(id)
	if err != nil {
		return Tracker{}, err
	}
	records, err := m.loadAngles(id)
	if err != nil {
		return Tracker{}, err
	}
	records = m.mergeMirror(id, records)
	var durable *angleRecord
	for i := range records {
		if records[i].ReadingID != "" {
			durable = &records[i]
		}
	}
	if durable != nil {
		item.Angle = durable.Angle
	} else {
		item.Angle = item.BaseAngle
	}
	if err := m.store.Save(item); err != nil {
		return Tracker{}, err
	}
	return item, nil
}

func (m *Mover) loadAngles(id string) ([]angleRecord, error) {
	rows, err := m.fs.ReadJSONL("trackers/" + id + "/angles.jsonl")
	if err != nil {
		return nil, err
	}
	records := make([]angleRecord, 0, len(rows))
	for _, row := range rows {
		at, _ := row["At"].(string)
		parsed, _ := time.Parse(time.RFC3339, at)
		angle, _ := row["Angle"].(float64)
		readingID, _ := row["ReadingID"].(string)
		records = append(records, angleRecord{Angle: angle, ReadingID: readingID, At: parsed})
	}
	return records, nil
}

func (m *Mover) mergeMirror(id string, records []angleRecord) []angleRecord {
	mirrored, ok := m.mirror[id]
	if !ok {
		return records
	}
	return append(records, mirrored...)
}
