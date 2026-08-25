package lot

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Cycle struct {
	mu       sync.RWMutex
	state    model.ProcessState
	ctx      context.Context
	cancel   context.CancelCauseFunc
	children sync.WaitGroup
}

func NewCycle(parent context.Context, state model.ProcessState) (*Cycle, error) {
	if parent == nil {
		return nil, errors.New("parent context is required")
	}
	if err := state.Validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancelCause(parent)
	return &Cycle{state: state, ctx: ctx, cancel: cancel}, nil
}

func (cycle *Cycle) Context() context.Context {
	return cycle.ctx
}

func (cycle *Cycle) State() model.ProcessState {
	cycle.mu.RLock()
	defer cycle.mu.RUnlock()
	return cycle.state
}

func (cycle *Cycle) Advance(next model.Phase, at time.Time) (model.ProcessState, error) {
	cycle.mu.Lock()
	defer cycle.mu.Unlock()
	state, err := cycle.state.Advance(next, at)
	if err != nil {
		return cycle.state, err
	}
	cycle.state = state
	if next.Terminal() {
		cycle.cancel(fmt.Errorf("cycle reached %s", next))
	}
	return cycle.state, nil
}

func (cycle *Cycle) Abort(reason string, at time.Time) model.ProcessState {
	cycle.mu.Lock()
	defer cycle.mu.Unlock()
	cycle.state = cycle.state.Abort(reason, at)
	cycle.cancel(errors.New(reason))
	return cycle.state
}

func (cycle *Cycle) StartChild(run func(context.Context)) error {
	if run == nil {
		return errors.New("child function is required")
	}
	select {
	case <-cycle.ctx.Done():
		return context.Cause(cycle.ctx)
	default:
	}
	cycle.children.Add(1)
	go func() {
		defer cycle.children.Done()
		run(cycle.ctx)
	}()
	return nil
}

func (cycle *Cycle) WaitChildren(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		cycle.children.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}
