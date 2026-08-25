package chamber

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/model"
)

func (coordinator *Coordinator) AcceptGas(chamberID string, evidence model.Evidence) (State, error) {
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if evidence.Kind != model.EvidenceGas {
			return errors.New("gas evidence kind is required")
		}
		if evidence.ChamberID != state.ID || evidence.WaferID != state.WaferID {
			return errors.New("gas evidence ownership mismatch")
		}
		if evidence.Revision != state.RecipeRevision || evidence.Generation != state.Generation {
			return errors.New("gas evidence generation mismatch")
		}
		state.Evidence[model.EvidenceGas] = evidence
		state.GasStable = true
		return nil
	})
}

func (coordinator *Coordinator) BindAbatement(chamberID string, lease model.Identity) (State, error) {
	if lease.Empty() {
		return State{}, errors.New("abatement lease is required")
	}
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if state.OwnerOperation.Empty() {
			return errors.New("chamber is not assigned")
		}
		state.AbatementLease = lease
		return nil
	})
}

func (coordinator *Coordinator) Ignite(chamberID string) (State, error) {
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if !state.PressureStable || !state.GasStable || state.AbatementLease.Empty() {
			return fmt.Errorf("chamber %s interlocks are incomplete", chamberID)
		}
		evidence := make([]model.Evidence, 0, len(state.Evidence))
		for _, item := range state.Evidence {
			evidence = append(evidence, item)
		}
		process := model.ProcessState{ChamberID: state.ID, WaferID: state.WaferID, Revision: state.RecipeRevision, Generation: state.Generation}
		if err := model.RequireKinds(process, evidence, model.EvidencePressure, model.EvidenceGas); err != nil {
			return err
		}
		state.RFActive = true
		state.Phase = model.PhasePlasma
		return nil
	})
}

func (coordinator *Coordinator) StopRF(chamberID string) (State, error) {
	return coordinator.registry.Update(chamberID, func(state *State) error {
		state.RFActive = false
		if state.Phase == model.PhasePlasma {
			state.Phase = model.PhaseEndpoint
		}
		return nil
	})
}

func (coordinator *Coordinator) MarkEndpoint(chamberID string, evidence model.Evidence) (State, error) {
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if evidence.Kind != model.EvidenceEndpoint {
			return errors.New("endpoint evidence kind is required")
		}
		if evidence.ChamberID != state.ID || evidence.WaferID != state.WaferID {
			return errors.New("endpoint evidence ownership mismatch")
		}
		if evidence.Revision != state.RecipeRevision || evidence.Generation != state.Generation {
			return errors.New("endpoint evidence generation mismatch")
		}
		state.Evidence[model.EvidenceEndpoint] = evidence
		state.EndpointReached = true
		return nil
	})
}
