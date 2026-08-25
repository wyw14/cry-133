package abatement

import (
	"testing"

	"github.com/wyw14/cry-133/internal/model"
)

// newPool builds a fresh abatement pool with the given capacity so each test
// starts from a clean ledger.
func newPool(t *testing.T, capacity int) *Pool {
	t.Helper()
	pool, err := NewPool(model.FixedClock{}, capacity)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	return pool
}

// TestPoolReleaseStaleLeasePreservesCurrentOccupancy reproduces the late-cleanup
// race: chamber B's prior lot released its tail-gas lease and B's current lot
// then acquired a fresh lease (lighting RF). When the retired lot's cleanup
// arrives late and re-releases the stale handle, it must not revoke B's current
// lease or return its capacity to the pool — otherwise C can acquire the same
// capacity and B's exhaust path closes.
func TestPoolReleaseStaleLeasePreservesCurrentOccupancy(t *testing.T) {
	pool := newPool(t, 100)

	prior, err := pool.Acquire("etch-b", model.NewIdentity("op-b-prior"), 40)
	if err != nil {
		t.Fatalf("Acquire prior B lease: %v", err)
	}
	if err := pool.Release(prior); err != nil {
		t.Fatalf("Release prior B lease: %v", err)
	}

	active, err := pool.Acquire("etch-b", model.NewIdentity("op-b-active"), 40)
	if err != nil {
		t.Fatalf("Acquire active B lease: %v", err)
	}

	// The retired lot's late cleanup re-releases the stale prior handle.
	if err := pool.Release(prior); err != nil {
		t.Fatalf("Release stale prior lease returned error: %v", err)
	}

	current, ok := pool.Current("etch-b")
	if !ok {
		t.Fatalf("B's active lease was revoked by a stale release")
	}
	if current.ID != active.ID {
		t.Fatalf("B's active lease id changed: want %s, got %s", active.ID, current.ID)
	}
	used, limit := pool.Usage()
	if used != 40 || limit != 100 {
		t.Fatalf("capacity accounting changed after stale release: used=%d limit=%d", used, limit)
	}

	// C must not be able to grab capacity that B still legitimately owns.
	if _, err := pool.Acquire("etch-c", model.NewIdentity("op-c"), 70); err == nil {
		t.Fatalf("C acquired capacity that B still owns; pool over-released")
	}
}

// TestCoordinatorReleaseStaleSurfacesNewerLease confirms the coordinator flags
// a stale release rather than silently succeeding, so callers can record an
// incident instead of corrupting chamber occupancy.
func TestCoordinatorReleaseStaleSurfacesNewerLease(t *testing.T) {
	chambers := newChamberCoordinator(t)
	coordinator, err := NewCoordinator(newPool(t, 100), chambers)
	if err != nil {
		t.Fatalf("NewCoordinator: %v", err)
	}

	if _, err := chambers.Assign(newProcess("etch-b", model.PhaseComplete)); err != nil {
		t.Fatalf("assign B prior: %v", err)
	}
	prior, err := coordinator.Acquire("etch-b", model.NewIdentity("op-b-prior"), 40)
	if err != nil {
		t.Fatalf("Acquire prior B lease: %v", err)
	}
	if err := coordinator.Release(prior); err != nil {
		t.Fatalf("Release prior B lease: %v", err)
	}

	if _, err := chambers.Assign(newProcess("etch-b", model.PhaseLoading)); err != nil {
		t.Fatalf("assign B active: %v", err)
	}
	active, err := coordinator.Acquire("etch-b", model.NewIdentity("op-b-active"), 40)
	if err != nil {
		t.Fatalf("Acquire active B lease: %v", err)
	}

	// The retired lot's late cleanup re-releases the stale prior handle.
	err = coordinator.Release(prior)
	if err == nil {
		t.Fatalf("stale release silently succeeded")
	}

	current, ok := coordinator.Current("etch-b")
	if !ok {
		t.Fatalf("B's current lease was revoked by stale release")
	}
	if current.ID != active.ID {
		t.Fatalf("stale lease displaced the current grant: want %s, got %s", active.ID, current.ID)
	}
	used, _ := coordinator.Usage()
	if used != 40 {
		t.Fatalf("capacity leaked after stale release: used=%d", used)
	}
}
