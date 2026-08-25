package abatement

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
)

type Coordinator struct {
	pool     *Pool
	chambers *chamber.Coordinator
}

func NewCoordinator(pool *Pool, chambers *chamber.Coordinator) (*Coordinator, error) {
	if pool == nil || chambers == nil {
		return nil, errors.New("abatement pool and chamber coordinator are required")
	}
	return &Coordinator{pool: pool, chambers: chambers}, nil
}

func (coordinator *Coordinator) Acquire(chamberID string, operationID model.Identity, capacity int) (Lease, error) {
	lease, err := coordinator.pool.Acquire(chamberID, operationID, capacity)
	if err != nil {
		return Lease{}, err
	}
	if _, err = coordinator.chambers.BindAbatement(chamberID, lease.ID); err != nil {
		coordinator.pool.Release(lease)
		return Lease{}, fmt.Errorf("bind abatement lease: %w", err)
	}
	return lease, nil
}

func (coordinator *Coordinator) Release(lease Lease) error {
	if err := coordinator.pool.Release(lease); err != nil {
		return err
	}
	current, ok := coordinator.pool.Current(lease.ChamberID)
	if ok && current.ID != lease.ID {
		return errors.New("a newer abatement lease remains active")
	}
	return nil
}

func (coordinator *Coordinator) PermitPurge(chamberID string) error {
	lease, ok := coordinator.pool.Current(chamberID)
	if !ok {
		return fmt.Errorf("chamber %s has no abatement lease for purge", chamberID)
	}
	if lease.Capacity < 1 {
		return errors.New("abatement lease has no purge capacity")
	}
	return nil
}

func (coordinator *Coordinator) Current(chamberID string) (Lease, bool) {
	return coordinator.pool.Current(chamberID)
}

func (coordinator *Coordinator) Usage() (int, int) {
	return coordinator.pool.Usage()
}

func (coordinator *Coordinator) Leases() []Lease {
	return coordinator.pool.Leases()
}
