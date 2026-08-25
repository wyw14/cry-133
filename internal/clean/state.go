package clean

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Mode string

const (
	ModeIdle      Mode = "idle"
	ModeDryClean  Mode = "dry_clean"
	ModeWetClean  Mode = "wet_clean"
	ModeSeasoning Mode = "seasoning"
)

type State struct {
	ChamberID         string         `json:"chamber_id"`
	Mode              Mode           `json:"mode"`
	CleanRevision     uint64         `json:"clean_revision"`
	SeasoningRevision uint64         `json:"seasoning_revision"`
	RecipeRevision    uint64         `json:"recipe_revision"`
	OperationID       model.Identity `json:"operation_id"`
	StartedAt         time.Time      `json:"started_at"`
	CompletedAt       time.Time      `json:"completed_at"`
}

func (state State) Validate() error {
	if state.ChamberID == "" {
		return errors.New("clean chamber is required")
	}
	switch state.Mode {
	case ModeIdle, ModeDryClean, ModeWetClean, ModeSeasoning:
	default:
		return fmt.Errorf("clean mode %q is invalid", state.Mode)
	}
	if state.CleanRevision == 0 || state.SeasoningRevision == 0 || state.RecipeRevision == 0 {
		return errors.New("clean and recipe revisions must be positive")
	}
	return nil
}

type Registry struct {
	mu     sync.RWMutex
	clock  model.Clock
	states map[string]State
}

func NewRegistry(clock model.Clock, chambers ...string) (*Registry, error) {
	if clock == nil {
		return nil, errors.New("clock is required")
	}
	registry := &Registry{clock: clock, states: map[string]State{}}
	for _, chamberID := range chambers {
		if chamberID == "" {
			return nil, errors.New("chamber id is required")
		}
		registry.states[chamberID] = State{ChamberID: chamberID, Mode: ModeIdle, CleanRevision: 1, SeasoningRevision: 1, RecipeRevision: 1}
	}
	return registry, nil
}

func (registry *Registry) Get(chamberID string) (State, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	state, ok := registry.states[chamberID]
	return state, ok
}

func (registry *Registry) Update(chamberID string, mutate func(*State) error) (State, error) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	state, ok := registry.states[chamberID]
	if !ok {
		return State{}, fmt.Errorf("clean state for chamber %s not found", chamberID)
	}
	if err := mutate(&state); err != nil {
		return State{}, err
	}
	if err := state.Validate(); err != nil {
		return State{}, err
	}
	registry.states[chamberID] = state
	return state, nil
}

func (registry *Registry) List() []State {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	states := make([]State, 0, len(registry.states))
	for _, state := range registry.states {
		states = append(states, state)
	}
	return states
}
