package tracker

import (
	"time"
)

type Locker struct {
	store *Store
}

func NewLocker(store *Store) *Locker {
	return &Locker{store: store}
}

func (l *Locker) Lock(id string) (Tracker, error) {
	item, err := l.store.Get(id)
	if err != nil {
		return Tracker{}, err
	}
	item.Locked = true
	item.Angle = 0
	item.UpdatedAt = time.Now().UTC()
	if err := l.store.Save(item); err != nil {
		return Tracker{}, err
	}
	return item, nil
}

func (l *Locker) Unlock(id string) (Tracker, error) {
	item, err := l.store.Get(id)
	if err != nil {
		return Tracker{}, err
	}
	item.Locked = false
	item.UpdatedAt = time.Now().UTC()
	if err := l.store.Save(item); err != nil {
		return Tracker{}, err
	}
	return item, nil
}

func (l *Locker) IsLocked(id string) (bool, error) {
	item, err := l.store.Get(id)
	if err != nil {
		return false, err
	}
	return item.Locked, nil
}
