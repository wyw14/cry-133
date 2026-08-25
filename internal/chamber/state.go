package chamber

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type State struct {
	ID                string                                `json:"id"`
	OwnerOperation    model.Identity                        `json:"owner_operation"`
	WaferID           model.Identity                        `json:"wafer_id"`
	Generation        uint64                                `json:"generation"`
	RecipeRevision    uint64                                `json:"recipe_revision"`
	SeasoningRevision uint64                                `json:"seasoning_revision"`
	Phase             model.Phase                           `json:"phase"`
	PressureCommand   uint64                                `json:"pressure_command"`
	PressureStable    bool                                  `json:"pressure_stable"`
	GasStable         bool                                  `json:"gas_stable"`
	RFActive          bool                                  `json:"rf_active"`
	EndpointReached   bool                                  `json:"endpoint_reached"`
	AbatementLease    model.Identity                        `json:"abatement_lease"`
	UpdatedAt         time.Time                             `json:"updated_at"`
	Evidence          map[model.EvidenceKind]model.Evidence `json:"evidence"`
}

func NewState(id string) State {
	return State{ID: id, Phase: model.PhaseComplete, Evidence: map[model.EvidenceKind]model.Evidence{}}
}

func (state State) Validate() error {
	var failures []error
	if state.ID == "" {
		failures = append(failures, errors.New("chamber id is required"))
	}
	if !state.Phase.Valid() {
		failures = append(failures, fmt.Errorf("phase %q is invalid", state.Phase))
	}
	if state.OwnerOperation.Empty() != state.WaferID.Empty() {
		failures = append(failures, errors.New("operation and wafer ownership must move together"))
	}
	return errors.Join(failures...)
}

type Registry struct {
	mu     sync.RWMutex
	states map[string]State
	clock  model.Clock
}

func NewRegistry(clock model.Clock, ids ...string) (*Registry, error) {
	if clock == nil {
		return nil, errors.New("clock is required")
	}
	registry := &Registry{clock: clock, states: map[string]State{}}
	for _, id := range ids {
		if id == "" {
			return nil, errors.New("chamber id is required")
		}
		registry.states[id] = NewState(id)
	}
	return registry, nil
}

func (registry *Registry) Get(id string) (State, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	state, ok := registry.states[id]
	state.Evidence = cloneEvidence(state.Evidence)
	return state, ok
}

func (registry *Registry) List() []State {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	states := make([]State, 0, len(registry.states))
	for _, state := range registry.states {
		state.Evidence = cloneEvidence(state.Evidence)
		states = append(states, state)
	}
	return states
}

func (registry *Registry) Update(id string, mutate func(*State) error) (State, error) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	state, ok := registry.states[id]
	if !ok {
		return State{}, fmt.Errorf("chamber %s not found", id)
	}
	state.Evidence = cloneEvidence(state.Evidence)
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

func cloneEvidence(source map[model.EvidenceKind]model.Evidence) map[model.EvidenceKind]model.Evidence {
	target := make(map[model.EvidenceKind]model.Evidence, len(source))
	for kind, evidence := range source {
		target[kind] = evidence
	}
	return target
}
