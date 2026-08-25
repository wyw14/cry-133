package service

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/journal"
	"github.com/wyw14/cry-133/internal/model"
)

type RecoveryReport struct {
	Journal       journal.State `json:"journal"`
	Chambers      int           `json:"chambers"`
	Operations    int           `json:"operations"`
	RFResumes     []string      `json:"rf_resumes"`
	PlannedEvents int           `json:"planned_events"`
}

func (runtime *Runtime) RecoveryReport() (RecoveryReport, error) {
	state, err := journal.Verify(runtime.journal)
	if err != nil {
		return RecoveryReport{}, err
	}
	plan, err := journal.Plan(runtime.journal)
	if err != nil {
		return RecoveryReport{}, err
	}
	return RecoveryReport{
		Journal:       state,
		Chambers:      len(runtime.chambers.States()),
		Operations:    len(runtime.lots.List()),
		RFResumes:     runtime.rfRecovery.Resumed(),
		PlannedEvents: len(plan.Events),
	}, nil
}

func (runtime *Runtime) RestoreChambers(states []chamber.State) error {
	var failures []error
	for _, state := range states {
		if err := runtime.RecoverChamber(state); err != nil {
			failures = append(failures, fmt.Errorf("chamber %s: %w", state.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (runtime *Runtime) RecoveryIncident(message string) model.Incident {
	incident := model.NewIncident("", "recovery", "warning", message, runtime.clock.Now())
	runtime.recordIncident(incident)
	return incident
}
