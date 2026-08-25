package rf

import (
	"errors"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
)

type Ignition struct {
	controller *Controller
	chambers   *chamber.Coordinator
}

func NewIgnition(controller *Controller, chambers *chamber.Coordinator) (*Ignition, error) {
	if controller == nil || chambers == nil {
		return nil, errors.New("rf controller and chamber coordinator are required")
	}
	return &Ignition{controller: controller, chambers: chambers}, nil
}

func (ignition *Ignition) Ignite(chamberID string, operationID model.Identity) error {
	command, ok := ignition.controller.Owner(chamberID)
	if !ok {
		return errors.New("rf command is not prepared")
	}
	if command.OperationID != operationID {
		return errors.New("rf command belongs to another operation")
	}
	if _, err := ignition.chambers.Ignite(chamberID); err != nil {
		return err
	}
	if err := ignition.controller.Start(command); err != nil {
		ignition.chambers.StopRF(chamberID)
		return err
	}
	return nil
}

func (ignition *Ignition) Stop(chamberID string) error {
	ignition.controller.Stop(chamberID)
	_, err := ignition.chambers.StopRF(chamberID)
	return err
}

func (ignition *Ignition) Active(chamberID string) bool {
	return ignition.controller.Active(chamberID)
}
