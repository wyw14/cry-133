package gas

import (
	"errors"
	"fmt"
	"sync"
)

type PurgePermit interface {
	PermitPurge(chamberID string) error
}

type Coordinator struct {
	mu       sync.Mutex
	manifold *Manifold
	permits  PurgePermit
	active   map[string]string
}

func NewCoordinator(manifold *Manifold, permits PurgePermit) (*Coordinator, error) {
	if manifold == nil || permits == nil {
		return nil, errors.New("gas manifold and purge permit are required")
	}
	return &Coordinator{manifold: manifold, permits: permits, active: map[string]string{}}, nil
}

func (coordinator *Coordinator) Activate(chamberID, lineID string, flow float64) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if current := coordinator.active[chamberID]; current != "" && current != lineID {
		return fmt.Errorf("chamber %s already uses gas line %s", chamberID, current)
	}
	if err := coordinator.manifold.Open(lineID, flow); err != nil {
		return err
	}
	coordinator.active[chamberID] = lineID
	return nil
}

func (coordinator *Coordinator) Switch(chamberID, nextLine string, flow float64) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	current := coordinator.active[chamberID]
	if current == "" {
		return errors.New("chamber has no active gas line")
	}
	if current == nextLine {
		return errors.New("next gas line must differ from active line")
	}
	// Isolate and purge the prior gas line before admitting the next gas.
	// Opening the next branch while the old one still holds residual causes
	// both chemistries to mix in the chamber and the mass-spec log records
	// a forbidden mixed peak during the main-to-over-etch handoff.
	if err := coordinator.manifold.Close(current); err != nil {
		return fmt.Errorf("close prior gas: %w", err)
	}
	if err := coordinator.manifold.Isolate(current); err != nil {
		return fmt.Errorf("isolate prior gas: %w", err)
	}
	if err := coordinator.permits.PermitPurge(chamberID); err != nil {
		return fmt.Errorf("obtain purge permit: %w", err)
	}
	if err := coordinator.manifold.Purge(current); err != nil {
		return fmt.Errorf("purge prior gas: %w", err)
	}
	if err := coordinator.manifold.Close(current); err != nil {
		return fmt.Errorf("close purged gas: %w", err)
	}
	if err := coordinator.manifold.Open(nextLine, flow); err != nil {
		return fmt.Errorf("open next gas: %w", err)
	}
	coordinator.active[chamberID] = nextLine
	return nil
}

func (coordinator *Coordinator) ShutDown(chamberID string) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	lineID := coordinator.active[chamberID]
	if lineID == "" {
		return nil
	}
	if err := coordinator.manifold.Close(lineID); err != nil {
		return err
	}
	delete(coordinator.active, chamberID)
	return nil
}

func (coordinator *Coordinator) Active(chamberID string) string {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	return coordinator.active[chamberID]
}

func (coordinator *Coordinator) Events() []string {
	return coordinator.manifold.Events()
}
