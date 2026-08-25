package grid

import (
	"fmt"
	"time"

	"pvstation/internal/store"
)

type Contract struct {
	ID        string
	ArrayID   string
	CapKWh    float64
	MeterID   string
	CreatedAt time.Time
}

type ContractStore struct {
	fs *store.FileStore
}

func NewContractStore(fs *store.FileStore) *ContractStore {
	return &ContractStore{fs: fs}
}

func (s *ContractStore) Add(contract Contract) error {
	if contract.ArrayID == "" || contract.CapKWh <= 0 {
		return fmt.Errorf("contract needs an array and a positive cap")
	}
	contract.ID = contract.ArrayID + "-contract"
	contract.CreatedAt = time.Now().UTC()
	return s.fs.WriteJSON("grid/contracts/"+contract.ArrayID+".json", contract)
}

func (s *ContractStore) Get(arrayID string) (Contract, error) {
	var contract Contract
	if err := s.fs.ReadJSON("grid/contracts/"+arrayID+".json", &contract); err != nil {
		return Contract{}, fmt.Errorf("contract for %s: %w", arrayID, err)
	}
	return contract, nil
}
