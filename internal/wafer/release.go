package wafer

import (
	"errors"

	"github.com/wyw14/cry-133/internal/model"
)

type Release struct {
	registry *Registry
}

func NewRelease(registry *Registry) (*Release, error) {
	if registry == nil {
		return nil, errors.New("wafer registry is required")
	}
	return &Release{registry: registry}, nil
}

func (release *Release) MarkEndpointStored(id model.Identity) error {
	_, err := release.registry.Update(id, func(state *State) error {
		if state.Position != PositionChamber {
			return errors.New("endpoint evidence belongs to a wafer outside the chamber")
		}
		state.EndpointStored = true
		return nil
	})
	return err
}

func (release *Release) Release(id model.Identity) error {
	state, err := release.registry.Update(id, func(state *State) error {
		if state.Position != PositionChamber {
			return errors.New("only a chamber wafer can be released")
		}
		if !state.EndpointStored {
			return errors.New("durable endpoint evidence is required before wafer release")
		}
		state.Position = PositionLoadLock
		return nil
	})
	if err != nil {
		return err
	}
	_, err = release.registry.Update(state.ID, func(state *State) error {
		if state.Position != PositionLoadLock {
			return errors.New("released wafer must pass through load lock")
		}
		state.Position = PositionOutput
		state.Released = true
		return nil
	})
	return err
}

func (release *Release) IsReleased(id model.Identity) bool {
	state, ok := release.registry.Get(id)
	return ok && state.Released
}

func (release *Release) State(id model.Identity) (State, bool) {
	return release.registry.Get(id)
}
