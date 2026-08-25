package vacuum

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

type Sampler struct {
	receiver    *sensor.Receiver
	coordinator *Coordinator
	maxAge      time.Duration
}

func NewSampler(receiver *sensor.Receiver, coordinator *Coordinator, maxAge time.Duration) (*Sampler, error) {
	if receiver == nil || coordinator == nil {
		return nil, errors.New("receiver and coordinator are required")
	}
	if maxAge <= 0 {
		return nil, errors.New("pressure sample max age must be positive")
	}
	return &Sampler{receiver: receiver, coordinator: coordinator, maxAge: maxAge}, nil
}

func (sampler *Sampler) Observe(sample sensor.Sample) error {
	if sample.Kind != "pressure" && sample.Kind != "pressure_corrected" {
		return errors.New("sampler accepts pressure measurements only")
	}
	if err := sampler.receiver.Receive(sample); err != nil {
		return err
	}
	evidence, err := sensor.PressureEvidence(sample)
	if err != nil {
		return err
	}
	command, ok := sampler.coordinator.Active(sample.ChamberID)
	if !ok {
		return fmt.Errorf("chamber %s has no active pressure command", sample.ChamberID)
	}
	if sample.ObservedAt.Before(command.IssuedAt.Add(-sampler.maxAge)) {
		return errors.New("pressure measurement is older than the active command")
	}
	return sampler.coordinator.Accept(evidence)
}

func NewPressureSample(process model.ProcessState, command Command, sourceID string, value float64, at time.Time) sensor.Sample {
	return sensor.Sample{
		ID:           model.NewIdentity("sample"),
		SourceID:     sourceID,
		Kind:         "pressure",
		ChamberID:    process.ChamberID,
		WaferID:      process.WaferID,
		Revision:     process.Revision,
		Generation:   process.Generation,
		CommandEpoch: command.Epoch,
		Value:        value,
		ObservedAt:   at.UTC(),
	}
}
