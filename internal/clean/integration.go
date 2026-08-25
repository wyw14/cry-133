package clean

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/endpoint"
	"github.com/wyw14/cry-133/internal/model"
)

type BaselineCoordinator struct {
	clean     *Coordinator
	baselines *endpoint.Baselines
	clock     model.Clock
}

func NewBaselineCoordinator(clean *Coordinator, baselines *endpoint.Baselines, clock model.Clock) (*BaselineCoordinator, error) {
	if clean == nil || baselines == nil || clock == nil {
		return nil, errors.New("clean coordinator, baselines, and clock are required")
	}
	return &BaselineCoordinator{clean: clean, baselines: baselines, clock: clock}, nil
}

func (coordinator *BaselineCoordinator) Record(chamberID, recipeID string, recipeRevision uint64, lotID model.Identity, mean float64) (endpoint.Baseline, error) {
	state, ok := coordinator.clean.State(chamberID)
	if !ok {
		return endpoint.Baseline{}, fmt.Errorf("clean state for chamber %s not found", chamberID)
	}
	if state.Mode != ModeIdle {
		return endpoint.Baseline{}, errors.New("endpoint baseline requires an idle seasoned chamber")
	}
	if state.RecipeRevision != recipeRevision {
		return endpoint.Baseline{}, errors.New("endpoint baseline recipe revision is stale")
	}
	baseline := endpoint.Baseline{
		ID:        model.NewIdentity("baseline"),
		Key:       endpoint.BaselineKey{ChamberID: chamberID, RecipeID: recipeID, RecipeRevision: recipeRevision, SeasoningRevision: state.SeasoningRevision},
		LotID:     lotID,
		Mean:      mean,
		CreatedAt: coordinator.clock.Now(),
	}
	if err := coordinator.baselines.Put(baseline); err != nil {
		return endpoint.Baseline{}, err
	}
	return baseline, nil
}

func (coordinator *BaselineCoordinator) Select(chamberID, recipeID string, recipeRevision uint64) (endpoint.Baseline, error) {
	state, ok := coordinator.clean.State(chamberID)
	if !ok {
		return endpoint.Baseline{}, fmt.Errorf("clean state for chamber %s not found", chamberID)
	}
	key := endpoint.BaselineKey{ChamberID: chamberID, RecipeID: recipeID, RecipeRevision: recipeRevision, SeasoningRevision: state.SeasoningRevision}
	baseline, ok := coordinator.baselines.Compatible(key)
	if !ok {
		return endpoint.Baseline{}, errors.New("endpoint baseline does not match the current clean and recipe revisions")
	}
	return baseline, nil
}
