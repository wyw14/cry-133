package wafer

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/model"
)

type Transfer struct {
	registry *Registry
}

func NewTransfer(registry *Registry) (*Transfer, error) {
	if registry == nil {
		return nil, errors.New("wafer registry is required")
	}
	return &Transfer{registry: registry}, nil
}

func (transfer *Transfer) Register(process model.ProcessState) (State, error) {
	if err := process.Validate(); err != nil {
		return State{}, err
	}
	state := State{
		ID:          process.WaferID,
		LotID:       process.LotID,
		OperationID: process.OperationID,
		ChamberID:   process.ChamberID,
		Position:    PositionCassette,
		Generation:  process.Generation,
	}
	if err := transfer.registry.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (transfer *Transfer) Move(id model.Identity, from, to Position) (State, error) {
	return transfer.registry.Update(id, func(state *State) error {
		if state.Position != from {
			return fmt.Errorf("wafer %s is at %s, not %s", id, state.Position, from)
		}
		if !allowedMove(from, to) {
			return fmt.Errorf("wafer move %s to %s is not allowed", from, to)
		}
		state.Position = to
		return nil
	})
}

func allowedMove(from, to Position) bool {
	switch from {
	case PositionCassette:
		return to == PositionLoadLock
	case PositionLoadLock:
		return to == PositionChamber || to == PositionCassette
	case PositionChamber:
		return to == PositionLoadLock
	case PositionOutput:
		return false
	default:
		return false
	}
}

func (transfer *Transfer) Load(process model.ProcessState) (State, error) {
	state, ok := transfer.registry.Get(process.WaferID)
	if !ok {
		var err error
		state, err = transfer.Register(process)
		if err != nil {
			return State{}, err
		}
	}
	if state.OperationID != process.OperationID || state.Generation != process.Generation {
		return State{}, errors.New("wafer belongs to another operation generation")
	}
	if state.Position == PositionCassette {
		if _, err := transfer.Move(state.ID, PositionCassette, PositionLoadLock); err != nil {
			return State{}, err
		}
	}
	return transfer.Move(state.ID, PositionLoadLock, PositionChamber)
}

func (transfer *Transfer) State(id model.Identity) (State, bool) {
	return transfer.registry.Get(id)
}

func (transfer *Transfer) States() []State {
	return transfer.registry.List()
}
