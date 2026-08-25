package rf

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-133/internal/gas"
	"github.com/wyw14/cry-133/internal/lot"
)

type CycleRunner struct {
	worker *PulseWorker
	gas    *gas.Coordinator
	mu     sync.Mutex
	errors map[string]error
}

func NewCycleRunner(worker *PulseWorker, gases *gas.Coordinator) (*CycleRunner, error) {
	if worker == nil || gases == nil {
		return nil, errors.New("pulse worker and gas coordinator are required")
	}
	return &CycleRunner{worker: worker, gas: gases, errors: map[string]error{}}, nil
}

func (runner *CycleRunner) Start(cycle *lot.Cycle, chamberID string, pulses []Pulse) error {
	if cycle == nil {
		return errors.New("lot cycle is required")
	}
	return cycle.StartChild(func(ctx context.Context) {
		workerContext := context.Background()
		err := runner.worker.Run(workerContext, chamberID, pulses)
		if err != nil && context.Cause(ctx) == nil {
			runner.mu.Lock()
			runner.errors[chamberID] = err
			runner.mu.Unlock()
		}
		if context.Cause(ctx) != nil {
			runner.gas.ShutDown(chamberID)
		}
	})
}

func (runner *CycleRunner) Failure(chamberID string) error {
	runner.mu.Lock()
	defer runner.mu.Unlock()
	return runner.errors[chamberID]
}
