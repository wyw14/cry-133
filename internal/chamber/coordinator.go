package chamber

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/model"
)

type Coordinator struct {
	registry *Registry
}

func NewCoordinator(registry *Registry) (*Coordinator, error) {
	if registry == nil {
		return nil, errors.New("registry is required")
	}
	return &Coordinator{registry: registry}, nil
}

func (coordinator *Coordinator) Assign(process model.ProcessState) (State, error) {
	if err := process.Validate(); err != nil {
		return State{}, err
	}
	return coordinator.registry.Update(process.ChamberID, func(state *State) error {
		if !state.OwnerOperation.Empty() && !state.Phase.Terminal() {
			return fmt.Errorf("chamber %s belongs to %s", state.ID, state.OwnerOperation)
		}
		state.OwnerOperation = process.OperationID
		state.WaferID = process.WaferID
		state.Generation = process.Generation
		state.RecipeRevision = process.Revision
		state.Phase = process.Phase
		state.PressureStable = false
		state.GasStable = false
		state.RFActive = false
		state.EndpointReached = false
		state.AbatementLease = ""
		state.Evidence = map[model.EvidenceKind]model.Evidence{}
		return nil
	})
}

func (coordinator *Coordinator) BindPressureCommand(chamberID string, epoch uint64) (State, error) {
	if epoch == 0 {
		return State{}, errors.New("pressure command epoch must be positive")
	}
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if state.OwnerOperation.Empty() {
			return errors.New("chamber is not assigned")
		}
		state.PressureCommand = epoch
		state.PressureStable = false
		delete(state.Evidence, model.EvidencePressure)
		return nil
	})
}

func (coordinator *Coordinator) AcceptPressure(chamberID string, evidence model.Evidence) (State, error) {
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if !evidence.SameCycle(model.ProcessState{
			ChamberID:  state.ID,
			WaferID:    state.WaferID,
			Revision:   state.RecipeRevision,
			Generation: state.Generation,
		}) {
			return errors.New("pressure evidence belongs to another process cycle")
		}
		if evidence.CommandEpoch != state.PressureCommand {
			return fmt.Errorf("pressure epoch %d does not match active command %d", evidence.CommandEpoch, state.PressureCommand)
		}
		state.Evidence[model.EvidencePressure] = evidence
		state.PressureStable = true
		return nil
	})
}

func (coordinator *Coordinator) Permit(chamberID string, pressure []model.Evidence) error {
	state, ok := coordinator.registry.Get(chamberID)
	if !ok {
		return fmt.Errorf("chamber %s not found", chamberID)
	}
	valid := make([]model.Evidence, 0, len(pressure))
	for _, item := range pressure {
		if item.Kind == model.EvidencePressure && item.SameCycle(model.ProcessState{
			ChamberID:  state.ID,
			WaferID:    state.WaferID,
			Revision:   state.RecipeRevision,
			Generation: state.Generation,
		}) {
			valid = append(valid, item)
		}
	}
	if model.UniqueSources(valid) < 2 {
		return errors.New("chamber permit requires two independent pressure sources")
	}
	return nil
}

func (coordinator *Coordinator) State(chamberID string) (State, bool) {
	return coordinator.registry.Get(chamberID)
}

func (coordinator *Coordinator) States() []State {
	return coordinator.registry.List()
}
