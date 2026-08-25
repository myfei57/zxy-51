package grid

import (
	"pvstation/internal/inverter"
	"pvstation/internal/store"
)

type Limiter struct {
	fs        *store.FileStore
	inverters *inverter.Store
	ramper    *inverter.Ramper
	contracts *ContractStore
}

func NewLimiter(fs *store.FileStore, inverters *inverter.Store, ramper *inverter.Ramper, contracts *ContractStore) *Limiter {
	return &Limiter{fs: fs, inverters: inverters, ramper: ramper, contracts: contracts}
}

func (l *Limiter) ApplyLimit(invID string, limit float64, target float64) (inverter.Inverter, error) {
	if _, err := l.ramper.SetLimit(invID, limit); err != nil {
		return inverter.Inverter{}, err
	}
	return l.ramper.Ramp(invID, target)
}

func (l *Limiter) CurrentLimit(invID string) (float64, error) {
	item, err := l.inverters.Get(invID)
	if err != nil {
		return 0, err
	}
	return item.CurrentLimit, nil
}

func (l *Limiter) LimitExports(arrayID string, capKWh float64) (Contract, error) {
	contract := Contract{ArrayID: arrayID, CapKWh: capKWh}
	if err := l.contracts.Add(contract); err != nil {
		return Contract{}, err
	}
	return l.contracts.Get(arrayID)
}
