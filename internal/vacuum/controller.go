package vacuum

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
	WaferID     model.Identity `json:"wafer_id"`
	Revision    uint64         `json:"revision"`
	Generation  uint64         `json:"generation"`
	Epoch       uint64         `json:"epoch"`
	TargetMTorr float64        `json:"target_mtorr"`
	Tolerance   float64        `json:"tolerance"`
	IssuedAt    time.Time      `json:"issued_at"`
}

func (command Command) Validate() error {
	var failures []error
	if command.ID.Empty() || command.ChamberID == "" || command.WaferID.Empty() {
		failures = append(failures, errors.New("vacuum command ownership is required"))
	}
	if command.Revision == 0 || command.Generation == 0 || command.Epoch == 0 {
		failures = append(failures, errors.New("vacuum command generation is required"))
	}
	if command.TargetMTorr <= 0 || command.Tolerance <= 0 {
		failures = append(failures, errors.New("vacuum target and tolerance must be positive"))
	}
	return errors.Join(failures...)
}

type Controller struct {
	mu       sync.RWMutex
	clock    model.Clock
	commands map[string]Command
	epochs   map[string]uint64
}

func NewController(clock model.Clock) (*Controller, error) {
	if clock == nil {
		return nil, errors.New("clock is required")
	}
	return &Controller{clock: clock, commands: map[string]Command{}, epochs: map[string]uint64{}}, nil
}

func (controller *Controller) Begin(process model.ProcessState, target, tolerance float64) (Command, error) {
	if err := process.Validate(); err != nil {
		return Command{}, err
	}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.epochs[process.ChamberID]++
	command := Command{
		ID:          model.NewIdentity("vacuum-command"),
		ChamberID:   process.ChamberID,
		WaferID:     process.WaferID,
		Revision:    process.Revision,
		Generation:  process.Generation,
		Epoch:       controller.epochs[process.ChamberID],
		TargetMTorr: target,
		Tolerance:   tolerance,
		IssuedAt:    controller.clock.Now(),
	}
	if err := command.Validate(); err != nil {
		return Command{}, err
	}
	controller.commands[process.ChamberID] = command
	return command, nil
}

func (controller *Controller) Retry(chamberID string) (Command, error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	previous, ok := controller.commands[chamberID]
	if !ok {
		return Command{}, fmt.Errorf("chamber %s has no vacuum command", chamberID)
	}
	controller.epochs[chamberID]++
	previous.ID = model.NewIdentity("vacuum-command")
	previous.Epoch = controller.epochs[chamberID]
	previous.IssuedAt = controller.clock.Now()
	controller.commands[chamberID] = previous
	return previous, nil
}

func (controller *Controller) Active(chamberID string) (Command, bool) {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	command, ok := controller.commands[chamberID]
	return command, ok
}

func (controller *Controller) Stable(evidence model.Evidence) bool {
	controller.mu.RLock()
	command, ok := controller.commands[evidence.ChamberID]
	controller.mu.RUnlock()
	if !ok || evidence.Kind != model.EvidencePressure {
		return false
	}
	if evidence.WaferID != command.WaferID || evidence.Revision != command.Revision || evidence.Generation != command.Generation {
		return false
	}
	if evidence.CommandEpoch != command.Epoch {
		return false
	}
	delta := evidence.Value - command.TargetMTorr
	if delta < 0 {
		delta = -delta
	}
	return delta <= command.Tolerance
}
