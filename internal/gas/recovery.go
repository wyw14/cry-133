package gas

import (
	"errors"

	"github.com/wyw14/cry-133/internal/model"
)

type RecoveryState struct {
	ChamberID  string     `json:"chamber_id"`
	LineID     string     `json:"line_id"`
	Line       Line       `json:"line"`
	FrozenStep FrozenStep `json:"frozen_step"`
}

type Recovery struct {
	manifold    *Manifold
	coordinator *Coordinator
	steps       *StepBook
}

func NewRecovery(manifold *Manifold, coordinator *Coordinator, steps *StepBook) (*Recovery, error) {
	if manifold == nil || coordinator == nil || steps == nil {
		return nil, errors.New("gas recovery dependencies are required")
	}
	return &Recovery{manifold: manifold, coordinator: coordinator, steps: steps}, nil
}

func (recovery *Recovery) Restore(operationID string, state RecoveryState) error {
	if state.ChamberID == "" || state.LineID == "" {
		return errors.New("gas recovery ownership is required")
	}
	if err := recovery.steps.Restore(operationID, state.FrozenStep); err != nil {
		return err
	}
	if state.Line.State == LineFlowing {
		return recovery.coordinator.Activate(state.ChamberID, state.LineID, state.Line.FlowSCCM)
	}
	return nil
}

func (recovery *Recovery) Apply(event model.Event) error {
	if event.Type != "gas.snapshot" {
		return nil
	}
	state, err := model.DecodeEvent[RecoveryState](event)
	if err != nil {
		return err
	}
	return recovery.Restore(event.AggregateID, state)
}
