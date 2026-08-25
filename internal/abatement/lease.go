package abatement

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Lease struct {
	ID          model.Identity `json:"id"`
	ChamberID   string         `json:"chamber_id"`
	OperationID model.Identity `json:"operation_id"`
	Capacity    int            `json:"capacity"`
	Fence       uint64         `json:"fence"`
	GrantedAt   time.Time      `json:"granted_at"`
}

func (lease Lease) Validate() error {
	var failures []error
	if lease.ID.Empty() || lease.ChamberID == "" || lease.OperationID.Empty() {
		failures = append(failures, errors.New("abatement lease ownership is required"))
	}
	if lease.Capacity <= 0 || lease.Fence == 0 {
		failures = append(failures, errors.New("abatement capacity and fence must be positive"))
	}
	return errors.Join(failures...)
}

type Pool struct {
	mu     sync.Mutex
	clock  model.Clock
	limit  int
	used   int
	fence  uint64
	leases map[string]Lease
}

func NewPool(clock model.Clock, limit int) (*Pool, error) {
	if clock == nil || limit < 1 {
		return nil, errors.New("clock and positive abatement limit are required")
	}
	return &Pool{clock: clock, limit: limit, leases: map[string]Lease{}}, nil
}

func (pool *Pool) Acquire(chamberID string, operationID model.Identity, capacity int) (Lease, error) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	if chamberID == "" || operationID.Empty() || capacity <= 0 {
		return Lease{}, errors.New("abatement acquisition is incomplete")
	}
	if current, ok := pool.leases[chamberID]; ok {
		if current.OperationID == operationID && current.Capacity == capacity {
			return current, nil
		}
		return Lease{}, fmt.Errorf("chamber %s already holds lease %s", chamberID, current.ID)
	}
	// The capacity check and the lease commit must run under one critical
	// section. Releasing the lock between them let concurrent chambers each
	// observe headroom that the others were about to consume, so the sum of
	// active leases could exceed the abatement limit and every chamber still
	// believed its lease was granted before igniting plasma.
	if pool.used+capacity > pool.limit {
		remaining := pool.limit - pool.used
		return Lease{}, fmt.Errorf("abatement capacity %d exceeds available %d", capacity, remaining)
	}
	pool.fence++
	lease := Lease{
		ID:          model.NewIdentity("abatement-lease"),
		ChamberID:   chamberID,
		OperationID: operationID,
		Capacity:    capacity,
		Fence:       pool.fence,
		GrantedAt:   pool.clock.Now(),
	}
	pool.leases[chamberID] = lease
	pool.used += capacity
	return lease, nil
}

func (pool *Pool) Release(lease Lease) error {
	if err := lease.Validate(); err != nil {
		return err
	}
	pool.mu.Lock()
	defer pool.mu.Unlock()
	current, ok := pool.leases[lease.ChamberID]
	if !ok {
		return nil
	}
	if current.ID != lease.ID || current.Fence != lease.Fence || current.OperationID != lease.OperationID {
		return errors.New("abatement release does not match the current fenced lease")
	}
	delete(pool.leases, lease.ChamberID)
	pool.used -= current.Capacity
	return nil
}

func (pool *Pool) Current(chamberID string) (Lease, bool) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	lease, ok := pool.leases[chamberID]
	return lease, ok
}

func (pool *Pool) Leases() []Lease {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	leases := make([]Lease, 0, len(pool.leases))
	for _, lease := range pool.leases {
		leases = append(leases, lease)
	}
	sort.Slice(leases, func(left, right int) bool { return leases[left].Fence < leases[right].Fence })
	return leases
}

func (pool *Pool) Usage() (used, limit int) {
	pool.mu.Lock()
	defer pool.mu.Unlock()
	return pool.used, pool.limit
}
