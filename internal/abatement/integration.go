package abatement

import (
	"errors"

	"github.com/wyw14/cry-133/internal/model"
)

type Igniter interface {
	Ignite(chamberID string, operationID model.Identity) error
}

type PlasmaGate struct {
	coordinator *Coordinator
	igniter     Igniter
}

func NewPlasmaGate(coordinator *Coordinator, igniter Igniter) (*PlasmaGate, error) {
	if coordinator == nil || igniter == nil {
		return nil, errors.New("abatement coordinator and igniter are required")
	}
	return &PlasmaGate{coordinator: coordinator, igniter: igniter}, nil
}

func (gate *PlasmaGate) Start(chamberID string, operationID model.Identity, capacity int) (Lease, error) {
	lease, err := gate.coordinator.Acquire(chamberID, operationID, capacity)
	if err != nil {
		return Lease{}, err
	}
	if err := gate.igniter.Ignite(chamberID, operationID); err != nil {
		gate.coordinator.Release(lease)
		return Lease{}, err
	}
	return lease, nil
}
