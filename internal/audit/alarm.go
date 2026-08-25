package audit

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"pvstation/internal/store"
)

type Alarm struct {
	ID        string
	Level     string
	Subject   string
	Message   string
	Resolved  bool
	CreatedAt time.Time
}

type AlarmStore struct {
	fs *store.FileStore
}

func NewAlarmStore(fs *store.FileStore) *AlarmStore {
	return &AlarmStore{fs: fs}
}

func (s *AlarmStore) Raise(level, subject, message string) (Alarm, error) {
	if subject == "" {
		return Alarm{}, fmt.Errorf("alarm subject is required")
	}
	alarms, err := s.List(0)
	if err != nil {
		return Alarm{}, err
	}
	alarm := Alarm{
		ID:        uuid.NewString(),
		Level:     level,
		Subject:   subject,
		Message:   message,
		Resolved:  false,
		CreatedAt: time.Now().UTC(),
	}
	alarms = append(alarms, alarm)
	if err := s.fs.WriteJSON("alarms/alarms.json", alarms); err != nil {
		return Alarm{}, err
	}
	return alarm, nil
}

func (s *AlarmStore) List(limit int) ([]Alarm, error) {
	var alarms []Alarm
	if err := s.fs.ReadJSON("alarms/alarms.json", &alarms); err != nil {
		alarms = nil
	}
	if limit > 0 && len(alarms) > limit {
		alarms = alarms[len(alarms)-limit:]
	}
	return alarms, nil
}

func (s *AlarmStore) Resolve(id string) (Alarm, error) {
	alarms, err := s.List(0)
	if err != nil {
		return Alarm{}, err
	}
	for i := range alarms {
		if alarms[i].ID == id {
			alarms[i].Resolved = true
			if err := s.rewrite(alarms); err != nil {
				return Alarm{}, err
			}
			return alarms[i], nil
		}
	}
	return Alarm{}, fmt.Errorf("alarm %s not found", id)
}

func (s *AlarmStore) rewrite(alarms []Alarm) error {
	return s.fs.WriteJSON("alarms/alarms.json", alarms)
}
