package vacuum

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-133/internal/model"
)

type State struct {
	Commands map[string]Command `json:"commands"`
}

type Recovery struct {
	mu         sync.Mutex
	controller *Controller
	restored   State
}

func NewRecovery(controller *Controller) (*Recovery, error) {
	if controller == nil {
		return nil, errors.New("vacuum controller is required")
	}
	return &Recovery{controller: controller, restored: State{Commands: map[string]Command{}}}, nil
}

func (recovery *Recovery) Restore(state State) error {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	for chamberID, command := range state.Commands {
		if chamberID == "" || command.ChamberID != chamberID {
			return errors.New("vacuum recovery command ownership is invalid")
		}
		if err := command.Validate(); err != nil {
			return err
		}
		recovery.restored.Commands[chamberID] = command
	}
	return nil
}

func (recovery *Recovery) Apply(event model.Event) error {
	if event.Type != "vacuum.snapshot" {
		return nil
	}
	state, err := model.DecodeEvent[State](event)
	if err != nil {
		return err
	}
	return recovery.Restore(state)
}

func (recovery *Recovery) Commands() map[string]Command {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	commands := make(map[string]Command, len(recovery.restored.Commands))
	for chamberID, command := range recovery.restored.Commands {
		commands[chamberID] = command
	}
	return commands
}
