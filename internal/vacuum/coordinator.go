package vacuum

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
)

type Coordinator struct {
	controller *Controller
	chambers   *chamber.Coordinator
}

func NewCoordinator(controller *Controller, chambers *chamber.Coordinator) (*Coordinator, error) {
	if controller == nil || chambers == nil {
		return nil, errors.New("vacuum controller and chamber coordinator are required")
	}
	return &Coordinator{controller: controller, chambers: chambers}, nil
}

func (coordinator *Coordinator) Begin(process model.ProcessState, target, tolerance float64) (Command, error) {
	command, err := coordinator.controller.Begin(process, target, tolerance)
	if err != nil {
		return Command{}, err
	}
	if _, err := coordinator.chambers.BindPressureCommand(process.ChamberID, command.Epoch); err != nil {
		return Command{}, fmt.Errorf("bind pressure command: %w", err)
	}
	return command, nil
}

func (coordinator *Coordinator) Retry(chamberID string) (Command, error) {
	command, ok := coordinator.controller.Active(chamberID)
	if !ok {
		return Command{}, fmt.Errorf("chamber %s has no vacuum command", chamberID)
	}
	if _, err := coordinator.chambers.BindPressureCommand(chamberID, command.Epoch); err != nil {
		return Command{}, fmt.Errorf("bind pressure retry: %w", err)
	}
	return command, nil
}

func (coordinator *Coordinator) Accept(evidence model.Evidence) error {
	if !coordinator.controller.Stable(evidence) {
		return errors.New("pressure evidence does not satisfy the active command")
	}
	if _, err := coordinator.chambers.AcceptPressure(evidence.ChamberID, evidence); err != nil {
		return fmt.Errorf("accept chamber pressure: %w", err)
	}
	return nil
}

func (coordinator *Coordinator) Active(chamberID string) (Command, bool) {
	return coordinator.controller.Active(chamberID)
}
