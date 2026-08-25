package lot

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/journal"
	"github.com/wyw14/cry-133/internal/model"
)

type Manager struct {
	mu       sync.RWMutex
	clock    model.Clock
	recorder *journal.Recorder
	recipes  *RecipeBook
	cycles   map[model.Identity]*Cycle
}

func NewManager(clock model.Clock, recorder *journal.Recorder, recipes *RecipeBook) (*Manager, error) {
	if clock == nil || recorder == nil || recipes == nil {
		return nil, errors.New("clock, recorder, and recipes are required")
	}
	return &Manager{
		clock:    clock,
		recorder: recorder,
		recipes:  recipes,
		cycles:   map[model.Identity]*Cycle{},
	}, nil
}

func (manager *Manager) Start(ctx context.Context, chamberID, recipeID string) (model.ProcessState, error) {
	recipe, ok := manager.recipes.Get(recipeID)
	if !ok {
		return model.ProcessState{}, fmt.Errorf("recipe %s not found", recipeID)
	}
	state := model.NewProcess(chamberID, recipe.ID, recipe.Revision, manager.clock.Now())
	cycle, err := NewCycle(ctx, state)
	if err != nil {
		return model.ProcessState{}, err
	}
	if _, err = manager.recorder.Record(state.OperationID.String(), "cycle.started", state); err != nil {
		return model.ProcessState{}, err
	}
	manager.mu.Lock()
	manager.cycles[state.OperationID] = cycle
	manager.mu.Unlock()
	return state, nil
}

func (manager *Manager) Get(id model.Identity) (model.ProcessState, bool) {
	manager.mu.RLock()
	cycle, ok := manager.cycles[id]
	manager.mu.RUnlock()
	if !ok {
		return model.ProcessState{}, false
	}
	return cycle.State(), true
}

func (manager *Manager) Cycle(id model.Identity) (*Cycle, bool) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	cycle, ok := manager.cycles[id]
	return cycle, ok
}

func (manager *Manager) Advance(id model.Identity, next model.Phase) (model.ProcessState, error) {
	cycle, ok := manager.Cycle(id)
	if !ok {
		return model.ProcessState{}, fmt.Errorf("operation %s not found", id)
	}
	state, err := cycle.Advance(next, manager.clock.Now())
	if err != nil {
		return model.ProcessState{}, err
	}
	if _, err = manager.recorder.Record(id.String(), "cycle.phase", state); err != nil {
		return model.ProcessState{}, err
	}
	return state, nil
}

func (manager *Manager) Abort(id model.Identity, reason string) (model.ProcessState, error) {
	cycle, ok := manager.Cycle(id)
	if !ok {
		return model.ProcessState{}, fmt.Errorf("operation %s not found", id)
	}
	state := cycle.Abort(reason, manager.clock.Now())
	if _, err := manager.recorder.Record(id.String(), "cycle.aborted", state); err != nil {
		return model.ProcessState{}, err
	}
	return state, nil
}

func (manager *Manager) List() []model.ProcessState {
	manager.mu.RLock()
	cycles := make([]*Cycle, 0, len(manager.cycles))
	for _, cycle := range manager.cycles {
		cycles = append(cycles, cycle)
	}
	manager.mu.RUnlock()
	states := make([]model.ProcessState, 0, len(cycles))
	for _, cycle := range cycles {
		states = append(states, cycle.State())
	}
	return states
}

func (manager *Manager) Apply(event model.Event) error {
	if event.Type != "cycle.started" && event.Type != "cycle.phase" && event.Type != "cycle.aborted" {
		return nil
	}
	state, err := model.DecodeEvent[model.ProcessState](event)
	if err != nil {
		return err
	}
	cycle, err := NewCycle(context.Background(), state)
	if err != nil {
		return err
	}
	manager.mu.Lock()
	manager.cycles[state.OperationID] = cycle
	manager.mu.Unlock()
	return nil
}

func DefaultRecipe() Recipe {
	return Recipe{
		ID:       "oxide-main",
		Revision: 1,
		Steps: []RecipeStep{
			{Name: "breakthrough", Gas: "CF4", FlowSCCM: 45, PressureMTorr: 85, RFWatts: 280, Duration: 20 * time.Second},
			{Name: "main-etch", Gas: "CHF3", FlowSCCM: 62, PressureMTorr: 65, RFWatts: 430, Duration: 70 * time.Second},
			{Name: "over-etch", Gas: "O2", FlowSCCM: 18, PressureMTorr: 45, RFWatts: 190, Duration: 15 * time.Second},
		},
	}
}
