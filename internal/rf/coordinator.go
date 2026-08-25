package rf

import (
	"context"
	"errors"
	"time"
)

type Pulse struct {
	Watts    float64
	Duration time.Duration
}

type PulseWorker struct {
	controller *Controller
	period     time.Duration
}

func NewPulseWorker(controller *Controller, period time.Duration) (*PulseWorker, error) {
	if controller == nil || period <= 0 {
		return nil, errors.New("rf controller and pulse period are required")
	}
	return &PulseWorker{controller: controller, period: period}, nil
}

func (worker *PulseWorker) Run(ctx context.Context, chamberID string, pulses []Pulse) error {
	if ctx == nil {
		return errors.New("pulse context is required")
	}
	for _, pulse := range pulses {
		if pulse.Watts <= 0 || pulse.Duration <= 0 {
			return errors.New("rf pulse is invalid")
		}
		remaining := pulse.Duration
		for remaining > 0 {
			select {
			case <-ctx.Done():
				worker.controller.Stop(chamberID)
				return context.Cause(ctx)
			case <-time.After(worker.period):
				if err := worker.controller.Pulse(chamberID, pulse.Watts); err != nil {
					return err
				}
				remaining -= worker.period
			}
		}
	}
	return nil
}
