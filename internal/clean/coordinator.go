package clean

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/endpoint"
	"github.com/wyw14/cry-133/internal/model"
)

type Coordinator struct {
	registry *Registry
	detector *endpoint.Detector
	clock    model.Clock
}

func NewCoordinator(registry *Registry, detector *endpoint.Detector, clock model.Clock) (*Coordinator, error) {
	if registry == nil || detector == nil || clock == nil {
		return nil, errors.New("clean registry, endpoint detector, and clock are required")
	}
	return &Coordinator{registry: registry, detector: detector, clock: clock}, nil
}

func (coordinator *Coordinator) Start(chamberID string, mode Mode) (State, error) {
	if mode != ModeDryClean && mode != ModeWetClean {
		return State{}, errors.New("clean cycle must be dry or wet")
	}
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if state.Mode != ModeIdle {
			return fmt.Errorf("chamber %s is already in %s", chamberID, state.Mode)
		}
		state.Mode = mode
		state.OperationID = model.NewIdentity("clean")
		state.StartedAt = coordinator.clock.Now()
		state.CompletedAt = coordinator.clock.Now().Add(-1)
		return nil
	})
}

func (coordinator *Coordinator) Complete(chamberID string, recipeRevision uint64) (State, error) {
	state, err := coordinator.registry.Update(chamberID, func(state *State) error {
		if state.Mode != ModeDryClean && state.Mode != ModeWetClean {
			return errors.New("chamber has no active clean cycle")
		}
		state.CleanRevision++
		state.SeasoningRevision++
		state.RecipeRevision = recipeRevision
		state.Mode = ModeSeasoning
		state.CompletedAt = coordinator.clock.Now()
		return nil
	})
	if err != nil {
		return State{}, err
	}
	coordinator.detector.Invalidate(chamberID, state.SeasoningRevision, state.RecipeRevision)
	return state, nil
}

func (coordinator *Coordinator) Season(chamberID string) (State, error) {
	return coordinator.registry.Update(chamberID, func(state *State) error {
		if state.Mode != ModeSeasoning {
			return errors.New("chamber is not awaiting seasoning")
		}
		state.Mode = ModeIdle
		return nil
	})
}

func (coordinator *Coordinator) State(chamberID string) (State, bool) {
	return coordinator.registry.Get(chamberID)
}

func (coordinator *Coordinator) States() []State {
	return coordinator.registry.List()
}
