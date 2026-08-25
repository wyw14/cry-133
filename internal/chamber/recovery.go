package chamber

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/model"
)

type RecoveryRF interface {
	RestoreOwner(chamberID string, operationID, waferID model.Identity, generation uint64) error
	Resume(chamberID string) error
}

type RecoveryCoordinator struct {
	registry *Registry
	rf       RecoveryRF
}

func NewRecoveryCoordinator(registry *Registry, rf RecoveryRF) (*RecoveryCoordinator, error) {
	if registry == nil || rf == nil {
		return nil, errors.New("registry and rf recovery are required")
	}
	return &RecoveryCoordinator{registry: registry, rf: rf}, nil
}

func (recovery *RecoveryCoordinator) Restore(state State) error {
	if err := state.Validate(); err != nil {
		return err
	}
	if _, err := recovery.registry.Update(state.ID, func(current *State) error {
		*current = state
		current.Evidence = cloneEvidence(state.Evidence)
		return nil
	}); err != nil {
		return fmt.Errorf("restore chamber: %w", err)
	}
	if err := recovery.rf.RestoreOwner(state.ID, state.OwnerOperation, state.WaferID, state.Generation); err != nil {
		return fmt.Errorf("restore rf ownership: %w", err)
	}
	if state.RFActive {
		if err := recovery.rf.Resume(state.ID); err != nil {
			return fmt.Errorf("resume rf: %w", err)
		}
	}
	return nil
}

func (recovery *RecoveryCoordinator) Apply(event model.Event) error {
	if event.Type != "chamber.snapshot" {
		return nil
	}
	state, err := model.DecodeEvent[State](event)
	if err != nil {
		return err
	}
	return recovery.Restore(state)
}
