package rf

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Command struct {
	ID          model.Identity `json:"id"`
	ChamberID   string         `json:"chamber_id"`
	OperationID model.Identity `json:"operation_id"`
	WaferID     model.Identity `json:"wafer_id"`
	Generation  uint64         `json:"generation"`
	Watts       float64        `json:"watts"`
	IssuedAt    time.Time      `json:"issued_at"`
}

type Output struct {
	CommandID model.Identity `json:"command_id"`
	Watts     float64        `json:"watts"`
	At        time.Time      `json:"at"`
}

type Controller struct {
	mu      sync.RWMutex
	clock   model.Clock
	owners  map[string]Command
	outputs map[string][]Output
	active  map[string]bool
}

func NewController(clock model.Clock) (*Controller, error) {
	if clock == nil {
		return nil, errors.New("clock is required")
	}
	return &Controller{clock: clock, owners: map[string]Command{}, outputs: map[string][]Output{}, active: map[string]bool{}}, nil
}

func (controller *Controller) Prepare(process model.ProcessState, watts float64) (Command, error) {
	if err := process.Validate(); err != nil {
		return Command{}, err
	}
	if watts <= 0 {
		return Command{}, errors.New("rf power must be positive")
	}
	command := Command{
		ID:          model.NewIdentity("rf-command"),
		ChamberID:   process.ChamberID,
		OperationID: process.OperationID,
		WaferID:     process.WaferID,
		Generation:  process.Generation,
		Watts:       watts,
		IssuedAt:    controller.clock.Now(),
	}
	controller.mu.Lock()
	controller.owners[process.ChamberID] = command
	controller.mu.Unlock()
	return command, nil
}

func (controller *Controller) Start(command Command) error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	owner, ok := controller.owners[command.ChamberID]
	if !ok || owner.ID != command.ID || owner.OperationID != command.OperationID || owner.WaferID != command.WaferID {
		return errors.New("rf command does not own the chamber")
	}
	controller.active[command.ChamberID] = true
	controller.outputs[command.ChamberID] = append(controller.outputs[command.ChamberID], Output{CommandID: command.ID, Watts: command.Watts, At: controller.clock.Now()})
	return nil
}

func (controller *Controller) Pulse(chamberID string, watts float64) error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if !controller.active[chamberID] {
		return fmt.Errorf("rf for chamber %s is inactive", chamberID)
	}
	command := controller.owners[chamberID]
	controller.outputs[chamberID] = append(controller.outputs[chamberID], Output{CommandID: command.ID, Watts: watts, At: controller.clock.Now()})
	return nil
}

func (controller *Controller) Stop(chamberID string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.active[chamberID] = false
}

func (controller *Controller) Active(chamberID string) bool {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.active[chamberID]
}

func (controller *Controller) Outputs(chamberID string) []Output {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return append([]Output(nil), controller.outputs[chamberID]...)
}

func (controller *Controller) Owner(chamberID string) (Command, bool) {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	command, ok := controller.owners[chamberID]
	return command, ok
}
