package gas

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

type FlowMonitor struct {
	receiver *sensor.Receiver
	chambers *chamber.Coordinator
	clock    model.Clock
}

func NewFlowMonitor(receiver *sensor.Receiver, chambers *chamber.Coordinator, clock model.Clock) (*FlowMonitor, error) {
	if receiver == nil || chambers == nil || clock == nil {
		return nil, errors.New("receiver, chamber coordinator, and clock are required")
	}
	return &FlowMonitor{receiver: receiver, chambers: chambers, clock: clock}, nil
}

func (monitor *FlowMonitor) Confirm(process model.ProcessState, sourceID string, flow float64) error {
	sample := sensor.Sample{
		ID:         model.NewIdentity("sample"),
		SourceID:   sourceID,
		Kind:       "gas_flow",
		ChamberID:  process.ChamberID,
		WaferID:    process.WaferID,
		Revision:   process.Revision,
		Generation: process.Generation,
		Value:      flow,
		ObservedAt: monitor.clock.Now(),
	}
	if err := monitor.receiver.Receive(sample); err != nil {
		return err
	}
	evidence, err := sensor.GasEvidence(sample)
	if err != nil {
		return err
	}
	if _, err := monitor.chambers.AcceptGas(process.ChamberID, evidence); err != nil {
		return fmt.Errorf("accept gas evidence: %w", err)
	}
	return nil
}

func (monitor *FlowMonitor) Online(sourceID string) bool {
	return monitor.receiver.Online(sourceID, 5*time.Second)
}
