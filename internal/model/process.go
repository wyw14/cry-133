package model

import (
	"errors"
	"fmt"
	"time"
)

type Phase string

const (
	PhaseLoading     Phase = "loading"
	PhasePumping     Phase = "pumping"
	PhaseStabilizing Phase = "stabilizing"
	PhasePlasma      Phase = "plasma"
	PhaseEndpoint    Phase = "endpoint"
	PhaseVenting     Phase = "venting"
	PhaseComplete    Phase = "complete"
	PhaseAbort       Phase = "abort"
)

var phaseOrder = map[Phase]int{
	PhaseLoading:     1,
	PhasePumping:     2,
	PhaseStabilizing: 3,
	PhasePlasma:      4,
	PhaseEndpoint:    5,
	PhaseVenting:     6,
	PhaseComplete:    7,
	PhaseAbort:       8,
}

func (phase Phase) Valid() bool {
	_, ok := phaseOrder[phase]
	return ok
}

func (phase Phase) Terminal() bool {
	return phase == PhaseComplete || phase == PhaseAbort
}

func CanAdvance(from, to Phase) bool {
	if !from.Valid() || !to.Valid() {
		return false
	}
	if from.Terminal() {
		return false
	}
	if to == PhaseAbort {
		return true
	}
	return phaseOrder[to] == phaseOrder[from]+1
}

type ProcessState struct {
	OperationID Identity  `json:"operation_id"`
	LotID       Identity  `json:"lot_id"`
	WaferID     Identity  `json:"wafer_id"`
	ChamberID   string    `json:"chamber_id"`
	RecipeID    string    `json:"recipe_id"`
	Revision    uint64    `json:"revision"`
	Generation  uint64    `json:"generation"`
	Phase       Phase     `json:"phase"`
	StartedAt   time.Time `json:"started_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Failure     string    `json:"failure,omitempty"`
}

func NewProcess(chamberID, recipeID string, revision uint64, now time.Time) ProcessState {
	return ProcessState{
		OperationID: NewIdentity("operation"),
		LotID:       NewIdentity("lot"),
		WaferID:     NewIdentity("wafer"),
		ChamberID:   chamberID,
		RecipeID:    recipeID,
		Revision:    revision,
		Generation:  1,
		Phase:       PhaseLoading,
		StartedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
}

func (state ProcessState) Validate() error {
	var failures []error
	if state.OperationID.Empty() {
		failures = append(failures, errors.New("operation id is required"))
	}
	if state.LotID.Empty() || state.WaferID.Empty() {
		failures = append(failures, errors.New("lot and wafer identities are required"))
	}
	if state.ChamberID == "" || state.RecipeID == "" {
		failures = append(failures, errors.New("chamber and recipe are required"))
	}
	if state.Revision == 0 || state.Generation == 0 {
		failures = append(failures, errors.New("revision and generation must be positive"))
	}
	if !state.Phase.Valid() {
		failures = append(failures, fmt.Errorf("phase %q is invalid", state.Phase))
	}
	return errors.Join(failures...)
}

func (state ProcessState) Advance(next Phase, at time.Time) (ProcessState, error) {
	if !CanAdvance(state.Phase, next) {
		return state, fmt.Errorf("phase transition %s to %s is not allowed", state.Phase, next)
	}
	state.Phase = next
	state.UpdatedAt = at.UTC()
	if next == PhaseAbort && state.Failure == "" {
		state.Failure = "process aborted"
	}
	return state, nil
}

func (state ProcessState) Abort(reason string, at time.Time) ProcessState {
	if state.Phase.Terminal() {
		return state
	}
	state.Phase = PhaseAbort
	state.Failure = reason
	state.UpdatedAt = at.UTC()
	return state
}
