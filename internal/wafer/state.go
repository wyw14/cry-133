package wafer

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Position string

const (
	PositionCassette Position = "cassette"
	PositionLoadLock Position = "load_lock"
	PositionChamber  Position = "chamber"
	PositionOutput   Position = "output"
)

type State struct {
	ID             model.Identity `json:"id"`
	LotID          model.Identity `json:"lot_id"`
	OperationID    model.Identity `json:"operation_id"`
	ChamberID      string         `json:"chamber_id"`
	Position       Position       `json:"position"`
	Generation     uint64         `json:"generation"`
	EndpointStored bool           `json:"endpoint_stored"`
	Released       bool           `json:"released"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (state State) Validate() error {
	var failures []error
	if state.ID.Empty() || state.LotID.Empty() || state.OperationID.Empty() {
		failures = append(failures, errors.New("wafer identities are required"))
	}
	if state.Generation == 0 {
		failures = append(failures, errors.New("wafer generation must be positive"))
	}
	switch state.Position {
	case PositionCassette, PositionLoadLock, PositionChamber, PositionOutput:
	default:
		failures = append(failures, fmt.Errorf("wafer position %q is invalid", state.Position))
	}
	if state.Released && state.Position != PositionOutput {
		failures = append(failures, errors.New("released wafer must be at output"))
	}
	return errors.Join(failures...)
}

type Registry struct {
	mu     sync.RWMutex
	clock  model.Clock
	states map[model.Identity]State
}

func NewRegistry(clock model.Clock) (*Registry, error) {
	if clock == nil {
		return nil, errors.New("clock is required")
	}
	return &Registry{clock: clock, states: map[model.Identity]State{}}, nil
}

func (registry *Registry) Put(state State) error {
	if err := state.Validate(); err != nil {
		return err
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	state.UpdatedAt = registry.clock.Now()
	registry.states[state.ID] = state
	return nil
}

func (registry *Registry) Update(id model.Identity, mutate func(*State) error) (State, error) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	state, ok := registry.states[id]
	if !ok {
		return State{}, fmt.Errorf("wafer %s not found", id)
	}
	if err := mutate(&state); err != nil {
		return State{}, err
	}
	state.UpdatedAt = registry.clock.Now()
	if err := state.Validate(); err != nil {
		return State{}, err
	}
	registry.states[id] = state
	return state, nil
}

func (registry *Registry) Get(id model.Identity) (State, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	state, ok := registry.states[id]
	return state, ok
}

func (registry *Registry) List() []State {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	states := make([]State, 0, len(registry.states))
	for _, state := range registry.states {
		states = append(states, state)
	}
	sort.Slice(states, func(left, right int) bool { return states[left].ID < states[right].ID })
	return states
}
