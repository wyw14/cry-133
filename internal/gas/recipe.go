package gas

import (
	"errors"
	"fmt"
	"sync"

	"github.com/wyw14/cry-133/internal/lot"
)

type FrozenStep struct {
	RecipeID string         `json:"recipe_id"`
	Revision uint64         `json:"revision"`
	Index    int            `json:"index"`
	Step     lot.RecipeStep `json:"step"`
}

type StepBook struct {
	mu     sync.RWMutex
	frozen map[string]FrozenStep
}

func NewStepBook() *StepBook {
	return &StepBook{frozen: map[string]FrozenStep{}}
}

func (book *StepBook) Freeze(operationID string, recipe lot.Recipe, index int) (FrozenStep, error) {
	if operationID == "" {
		return FrozenStep{}, errors.New("operation id is required")
	}
	if index < 0 || index >= len(recipe.Steps) {
		return FrozenStep{}, fmt.Errorf("recipe step %d is out of range", index)
	}
	frozen := FrozenStep{RecipeID: recipe.ID, Revision: recipe.Revision, Index: index, Step: recipe.Steps[index]}
	book.mu.Lock()
	book.frozen[operationID] = frozen
	book.mu.Unlock()
	return frozen, nil
}

func (book *StepBook) Current(operationID string) (FrozenStep, bool) {
	book.mu.RLock()
	defer book.mu.RUnlock()
	step, ok := book.frozen[operationID]
	return step, ok
}

func (book *StepBook) Release(operationID string) {
	book.mu.Lock()
	defer book.mu.Unlock()
	delete(book.frozen, operationID)
}

func (book *StepBook) Restore(operationID string, step FrozenStep) error {
	if operationID == "" || step.RecipeID == "" || step.Revision == 0 {
		return errors.New("operation and frozen recipe identity are required")
	}
	book.mu.Lock()
	book.frozen[operationID] = step
	book.mu.Unlock()
	return nil
}
