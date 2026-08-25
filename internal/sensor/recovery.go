package sensor

import (
	"errors"
	"sort"

	"github.com/wyw14/cry-133/internal/model"
)

type RecoveryState struct {
	Samples []Sample `json:"samples"`
}

type Recovery struct {
	receiver *Receiver
}

func NewRecovery(receiver *Receiver) (*Recovery, error) {
	if receiver == nil {
		return nil, errors.New("sensor receiver is required")
	}
	return &Recovery{receiver: receiver}, nil
}

func (recovery *Recovery) Restore(state RecoveryState) error {
	samples := append([]Sample(nil), state.Samples...)
	sort.SliceStable(samples, func(left, right int) bool {
		return samples[left].ObservedAt.Before(samples[right].ObservedAt)
	})
	for _, sample := range samples {
		if err := recovery.receiver.Receive(sample); err != nil {
			return err
		}
	}
	return nil
}

func (recovery *Recovery) Apply(event model.Event) error {
	if event.Type != "sensor.snapshot" {
		return nil
	}
	state, err := model.DecodeEvent[RecoveryState](event)
	if err != nil {
		return err
	}
	return recovery.Restore(state)
}
