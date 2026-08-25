package lot

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type RecipeStep struct {
	Name          string        `json:"name"`
	Gas           string        `json:"gas"`
	FlowSCCM      float64       `json:"flow_sccm"`
	PressureMTorr float64       `json:"pressure_mtorr"`
	RFWatts       float64       `json:"rf_watts"`
	Duration      time.Duration `json:"duration"`
}

func (step RecipeStep) Validate() error {
	var failures []error
	if strings.TrimSpace(step.Name) == "" || strings.TrimSpace(step.Gas) == "" {
		failures = append(failures, errors.New("step name and gas are required"))
	}
	if step.FlowSCCM <= 0 || step.PressureMTorr <= 0 {
		failures = append(failures, errors.New("step flow and pressure must be positive"))
	}
	if step.RFWatts < 0 || step.Duration <= 0 {
		failures = append(failures, errors.New("step power and duration are invalid"))
	}
	return errors.Join(failures...)
}

type Recipe struct {
	ID       string       `json:"id"`
	Revision uint64       `json:"revision"`
	Steps    []RecipeStep `json:"steps"`
}

func (recipe Recipe) Validate() error {
	if strings.TrimSpace(recipe.ID) == "" || recipe.Revision == 0 {
		return errors.New("recipe id and revision are required")
	}
	if len(recipe.Steps) == 0 {
		return errors.New("recipe needs at least one step")
	}
	var failures []error
	for index, step := range recipe.Steps {
		if err := step.Validate(); err != nil {
			failures = append(failures, fmt.Errorf("step %d: %w", index+1, err))
		}
	}
	return errors.Join(failures...)
}

type RecipeBook struct {
	mu      sync.RWMutex
	recipes map[string]Recipe
}

func NewRecipeBook() *RecipeBook {
	return &RecipeBook{recipes: map[string]Recipe{}}
}

func (book *RecipeBook) Put(recipe Recipe) error {
	if err := recipe.Validate(); err != nil {
		return err
	}
	book.mu.Lock()
	defer book.mu.Unlock()
	current, exists := book.recipes[recipe.ID]
	if exists && recipe.Revision <= current.Revision {
		return fmt.Errorf("recipe %s revision must exceed %d", recipe.ID, current.Revision)
	}
	copyRecipe := recipe
	copyRecipe.Steps = append([]RecipeStep(nil), recipe.Steps...)
	book.recipes[recipe.ID] = copyRecipe
	return nil
}

func (book *RecipeBook) Get(id string) (Recipe, bool) {
	book.mu.RLock()
	defer book.mu.RUnlock()
	recipe, ok := book.recipes[id]
	recipe.Steps = append([]RecipeStep(nil), recipe.Steps...)
	return recipe, ok
}

func (book *RecipeBook) IDs() []string {
	book.mu.RLock()
	defer book.mu.RUnlock()
	ids := make([]string, 0, len(book.recipes))
	for id := range book.recipes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
