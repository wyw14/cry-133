package vacuum

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

// mutableClock advances deterministically so retry rounds can be timed apart.
type mutableClock struct{ t time.Time }

func (clock *mutableClock) Now() time.Time { return clock.t }

func (clock *mutableClock) advance(d time.Duration) { clock.t = clock.t.Add(d) }

func newTestCoordinator(t *testing.T) (*Coordinator, *chamber.Coordinator, *Controller, *mutableClock) {
	t.Helper()
	clock := &mutableClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	registry, err := chamber.NewRegistry(clock, "etch-a")
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}
	chambers, err := chamber.NewCoordinator(registry)
	if err != nil {
		t.Fatalf("create chamber coordinator: %v", err)
	}
	controller, err := NewController(clock)
	if err != nil {
		t.Fatalf("create controller: %v", err)
	}
	coordinator, err := NewCoordinator(controller, chambers)
	if err != nil {
		t.Fatalf("create coordinator: %v", err)
	}
	return coordinator, chambers, controller, clock
}

func processFor(chamberID string) model.ProcessState {
	return model.ProcessState{
		OperationID: model.NewIdentity("operation"),
		LotID:       model.NewIdentity("lot"),
		WaferID:     model.NewIdentity("wafer"),
		ChamberID:   chamberID,
		RecipeID:    "oxide-main",
		Revision:    1,
		Generation:  1,
		Phase:       model.PhasePumping,
	}
}

func pressureEvidence(command Command, sourceID string, value float64, at time.Time) model.Evidence {
	evidence := model.NewEvidence(model.EvidencePressure, command.ChamberID, command.WaferID, command.Revision, command.Generation, at)
	evidence.SourceID = sourceID
	evidence.CommandEpoch = command.Epoch
	evidence.Value = value
	return evidence
}

func TestCoordinatorRetryAdvancesEpochAndRebindsChamber(t *testing.T) {
	coordinator, chambers, controller, clock := newTestCoordinator(t)
	process := processFor("etch-a")

	if _, err := chambers.Assign(process); err != nil {
		t.Fatalf("assign chamber: %v", err)
	}
	begin, err := coordinator.Begin(process, 65, 2.5)
	if err != nil {
		t.Fatalf("begin vacuum: %v", err)
	}
	if begin.Epoch != 1 {
		t.Fatalf("begin epoch = %d, want 1", begin.Epoch)
	}

	// First round: a within-tolerance sample confirms pressure against epoch 1.
	firstEvidence := pressureEvidence(begin, "gauge-1", 65, clock.Now())
	if !controller.Stable(firstEvidence) {
		t.Fatalf("first-round evidence should satisfy the begin command")
	}
	if _, err := chambers.AcceptPressure("etch-a", firstEvidence); err != nil {
		t.Fatalf("accept first-round pressure: %v", err)
	}
	if state, _ := chambers.State("etch-a"); !state.PressureStable {
		t.Fatalf("chamber should be stable after first-round confirmation")
	}

	// The first pressure-regulation round times out; the operator retries.
	clock.advance(time.Second)
	retry, err := coordinator.Retry("etch-a")
	if err != nil {
		t.Fatalf("retry vacuum: %v", err)
	}

	// The retry must mint a new round: new epoch, new identity, refreshed issue time.
	if retry.Epoch != 2 {
		t.Errorf("retry epoch = %d, want 2 (a new valve round)", retry.Epoch)
	}
	if retry.ID == begin.ID {
		t.Errorf("retry returned the old command identity %s", retry.ID)
	}
	if !retry.IssuedAt.After(begin.IssuedAt) {
		t.Errorf("retry issued at %v, want after begin %v", retry.IssuedAt, begin.IssuedAt)
	}

	// The chamber must be re-bound to the new epoch, with the prior round's
	// stabilization torn down so it cannot be carried forward.
	state, _ := chambers.State("etch-a")
	if state.PressureCommand != 2 {
		t.Errorf("chamber pressure command = %d, want 2", state.PressureCommand)
	}
	if state.PressureStable {
		t.Errorf("chamber must not remain stable across a retry round")
	}
	if _, ok := state.Evidence[model.EvidencePressure]; ok {
		t.Errorf("chamber must clear the prior round's pressure evidence on retry")
	}
}

func TestCoordinatorRetryRejectsStaleEpochEvidence(t *testing.T) {
	coordinator, chambers, controller, clock := newTestCoordinator(t)
	process := processFor("etch-a")

	if _, err := chambers.Assign(process); err != nil {
		t.Fatalf("assign chamber: %v", err)
	}
	begin, err := coordinator.Begin(process, 65, 2.5)
	if err != nil {
		t.Fatalf("begin vacuum: %v", err)
	}

	// Round one times out while the chamber is still fluctuating; retry the valve.
	clock.advance(time.Second)
	retry, err := coordinator.Retry("etch-a")
	if err != nil {
		t.Fatalf("retry vacuum: %v", err)
	}

	// Evidence carrying the previous (timed-out) epoch must not satisfy the
	// active command, even when its value happens to fall within tolerance.
	staleEvidence := pressureEvidence(begin, "gauge-1", 65, clock.Now())
	if controller.Stable(staleEvidence) {
		t.Fatalf("stale-epoch evidence must not satisfy the retry command")
	}
	if _, err := chambers.AcceptPressure("etch-a", staleEvidence); err == nil {
		t.Fatalf("chamber must reject stale-epoch pressure evidence")
	}

	// Only evidence bound to this round's epoch advances the chamber.
	freshEvidence := pressureEvidence(retry, "gauge-1", 65, clock.Now())
	if !controller.Stable(freshEvidence) {
		t.Fatalf("fresh-epoch evidence within tolerance should satisfy the retry command")
	}
	if _, err := chambers.AcceptPressure("etch-a", freshEvidence); err != nil {
		t.Fatalf("accept fresh-epoch pressure: %v", err)
	}
	state, _ := chambers.State("etch-a")
	if !state.PressureStable {
		t.Fatalf("chamber should stabilize once this round's valve and sampling agree")
	}
}

func TestCoordinatorRetryRequiresFreshSampling(t *testing.T) {
	// End-to-end through the sampler: after a retry, a sample that still
	// reports the timed-out round (older than the new command, stale epoch)
	// must be refused, while a fresh same-round sample is accepted.
	coordinator, chambers, _, clock := newTestCoordinator(t)
	buffer, err := sensor.NewBuffer(16)
	if err != nil {
		t.Fatalf("create buffer: %v", err)
	}
	receiver, err := sensor.NewReceiver(clock, buffer)
	if err != nil {
		t.Fatalf("create receiver: %v", err)
	}
	sampler, err := NewSampler(receiver, coordinator, 2*time.Second)
	if err != nil {
		t.Fatalf("create sampler: %v", err)
	}

	process := processFor("etch-a")
	if _, err := chambers.Assign(process); err != nil {
		t.Fatalf("assign chamber: %v", err)
	}
	begin, err := coordinator.Begin(process, 65, 2.5)
	if err != nil {
		t.Fatalf("begin vacuum: %v", err)
	}

	// The first round times out; advance the clock past the sample max age and retry.
	clock.advance(3 * time.Second)
	retry, err := coordinator.Retry("etch-a")
	if err != nil {
		t.Fatalf("retry vacuum: %v", err)
	}

	// A stale sample carrying the timed-out epoch (observed during round one)
	// must be rejected by the sampler bound to the new round.
	staleSample := NewPressureSample(process, begin, "gauge-1", 65, begin.IssuedAt)
	if err := sampler.Observe(staleSample); err == nil {
		t.Fatalf("sampler must reject a stale sample from the timed-out round")
	}

	// A fresh sample for the current round, within tolerance, is accepted.
	freshSample := NewPressureSample(process, retry, "gauge-1", 65, clock.Now())
	if err := sampler.Observe(freshSample); err != nil {
		t.Fatalf("sampler should accept a fresh same-round sample: %v", err)
	}
	state, _ := chambers.State("etch-a")
	if !state.PressureStable {
		t.Fatalf("chamber should stabilize on a fresh same-round sample")
	}
}
