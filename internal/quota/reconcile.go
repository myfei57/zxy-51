package quota

import (
	"pvstation/internal/grid"
)

type Reconciler struct {
	manager   *Manager
	ledger    *Ledger
	contracts *grid.ContractStore
}

func NewReconciler(manager *Manager, ledger *Ledger, contracts *grid.ContractStore) *Reconciler {
	return &Reconciler{manager: manager, ledger: ledger, contracts: contracts}
}

func (r *Reconciler) Reconcile(arrayID, month string) (Quota, error) {
	contract, err := r.contracts.Get(arrayID)
	if err != nil {
		return Quota{}, err
	}
	item, err := r.manager.Get(arrayID, month)
	if err != nil {
		item = Quota{ID: arrayID + "-" + month, ArrayID: arrayID, Month: month}
	}
	if item.AllocatedKWh < contract.CapKWh {
		item, err = r.manager.Allocate(arrayID, month, contract.CapKWh)
		if err != nil {
			return Quota{}, err
		}
	}
	return item, nil
}
