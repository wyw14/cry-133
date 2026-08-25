package service

import (
	"errors"
	"sort"
	"time"

	"github.com/wyw14/cry-133/internal/chamber"
	cleaning "github.com/wyw14/cry-133/internal/clean"
	"github.com/wyw14/cry-133/internal/endpoint"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/wafer"
)

type RuntimeSnapshot struct {
	Operations []model.ProcessState `json:"operations"`
	Chambers   []chamber.State      `json:"chambers"`
	Wafers     []wafer.State        `json:"wafers"`
	Clean      []cleaning.State     `json:"clean"`
	SavedAt    time.Time            `json:"saved_at"`
}

func (runtime *Runtime) LoadSnapshot() (RuntimeSnapshot, error) {
	var snapshot RuntimeSnapshot
	if !runtime.snapshots.Exists("runtime") {
		return snapshot, nil
	}
	if err := runtime.snapshots.Load("runtime", &snapshot); err != nil {
		return RuntimeSnapshot{}, err
	}
	if snapshot.SavedAt.IsZero() {
		return RuntimeSnapshot{}, errors.New("runtime snapshot has no save time")
	}
	return snapshot, nil
}

func (runtime *Runtime) recordIncident(incident model.Incident) {
	runtime.mu.Lock()
	defer runtime.mu.Unlock()
	runtime.incidents = append(runtime.incidents, incident)
	if len(runtime.incidents) > 512 {
		runtime.incidents = append([]model.Incident(nil), runtime.incidents[len(runtime.incidents)-512:]...)
	}
}

func (runtime *Runtime) Incidents() []model.Incident {
	runtime.mu.RLock()
	defer runtime.mu.RUnlock()
	incidents := append([]model.Incident(nil), runtime.incidents...)
	sort.SliceStable(incidents, func(left, right int) bool {
		return incidents[left].At.After(incidents[right].At)
	})
	return incidents
}

func (runtime *Runtime) RecoverChamber(state chamber.State) error {
	recovery, err := chamber.NewRecoveryCoordinator(runtime.chamberRegistry, runtime.rfRecovery)
	if err != nil {
		return err
	}
	if err := recovery.Restore(state); err != nil {
		runtime.recordIncident(model.NewIncident(state.OwnerOperation, "recovery", "critical", err.Error(), runtime.clock.Now()))
		return err
	}
	return nil
}

func (runtime *Runtime) MergeCompletion(pumpErr, endpointErr error) error {
	err := endpoint.MergeCycleResult(pumpErr, endpointErr)
	if err != nil {
		runtime.recordIncident(model.NewIncident("", "completion", "warning", err.Error(), runtime.clock.Now()))
	}
	return err
}
