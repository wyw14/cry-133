package endpoint

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type BaselineKey struct {
	ChamberID         string `json:"chamber_id"`
	RecipeID          string `json:"recipe_id"`
	RecipeRevision    uint64 `json:"recipe_revision"`
	SeasoningRevision uint64 `json:"seasoning_revision"`
}

func (key BaselineKey) Validate() error {
	if key.ChamberID == "" || key.RecipeID == "" {
		return errors.New("baseline chamber and recipe are required")
	}
	if key.RecipeRevision == 0 || key.SeasoningRevision == 0 {
		return errors.New("baseline revisions must be positive")
	}
	return nil
}

func (key BaselineKey) String() string {
	return fmt.Sprintf("%s/%s/%d/%d", key.ChamberID, key.RecipeID, key.RecipeRevision, key.SeasoningRevision)
}

type Baseline struct {
	ID        model.Identity `json:"id"`
	Key       BaselineKey    `json:"key"`
	LotID     model.Identity `json:"lot_id"`
	Mean      float64        `json:"mean"`
	CreatedAt time.Time      `json:"created_at"`
}

type Baselines struct {
	mu       sync.RWMutex
	values   map[string]Baseline
	chambers map[string]BaselineKey
}

func NewBaselines() *Baselines {
	return &Baselines{values: map[string]Baseline{}, chambers: map[string]BaselineKey{}}
}

func (baselines *Baselines) Put(baseline Baseline) error {
	if baseline.ID.Empty() || baseline.LotID.Empty() || baseline.CreatedAt.IsZero() {
		return errors.New("baseline identity, lot, and time are required")
	}
	if err := baseline.Key.Validate(); err != nil {
		return err
	}
	baselines.mu.Lock()
	defer baselines.mu.Unlock()
	baselines.values[baseline.Key.String()] = baseline
	baselines.chambers[baseline.Key.ChamberID] = baseline.Key
	return nil
}

func (baselines *Baselines) Get(key BaselineKey) (Baseline, bool) {
	baselines.mu.RLock()
	defer baselines.mu.RUnlock()
	baseline, ok := baselines.values[key.String()]
	return baseline, ok
}

func (baselines *Baselines) Current(chamberID string) (Baseline, bool) {
	baselines.mu.RLock()
	defer baselines.mu.RUnlock()
	key, ok := baselines.chambers[chamberID]
	if !ok {
		return Baseline{}, false
	}
	baseline, ok := baselines.values[key.String()]
	return baseline, ok
}

func (baselines *Baselines) Invalidate(chamberID string, seasoningRevision, recipeRevision uint64) int {
	baselines.mu.Lock()
	defer baselines.mu.Unlock()
	removed := 0
	for key, baseline := range baselines.values {
		if baseline.Key.ChamberID != chamberID {
			continue
		}
		if baseline.Key.SeasoningRevision != seasoningRevision || baseline.Key.RecipeRevision != recipeRevision {
			delete(baselines.values, key)
			removed++
		}
	}
	delete(baselines.chambers, chamberID)
	return removed
}

func (baselines *Baselines) Compatible(key BaselineKey) (Baseline, bool) {
	baseline, ok := baselines.Get(key)
	if !ok {
		return Baseline{}, false
	}
	return baseline, baseline.Key == key
}
