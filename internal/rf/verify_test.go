package rf

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/gas"
	"github.com/wyw14/cry-133/internal/lot"
	"github.com/wyw14/cry-133/internal/model"
)

type pulsePermit struct{}

func (pulsePermit) PermitPurge(string) error {
	return nil
}

func TestRecipeAbortStopsRFPulseWorker(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := model.FixedClock{Value: now}
	controller, err := NewController(clock)
	if err != nil {
		t.Fatal(err)
	}
	process := model.NewProcess("etch-a", "oxide-main", 1, now)
	command, err := controller.Prepare(process, 420)
	if err != nil {
		t.Fatal(err)
	}
	if err = controller.Start(command); err != nil {
		t.Fatal(err)
	}
	manifold, err := gas.NewManifold(clock, gas.Line{ID: "cf4-main", Gas: "CF4", Generation: 1})
	if err != nil {
		t.Fatal(err)
	}
	gases, err := gas.NewCoordinator(manifold, pulsePermit{})
	if err != nil {
		t.Fatal(err)
	}
	if err = gases.Activate(process.ChamberID, "cf4-main", 45); err != nil {
		t.Fatal(err)
	}
	worker, err := NewPulseWorker(controller, 2*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewCycleRunner(worker, gases)
	if err != nil {
		t.Fatal(err)
	}
	cycle, err := lot.NewCycle(context.Background(), process)
	if err != nil {
		t.Fatal(err)
	}
	if err = runner.Start(cycle, process.ChamberID, []Pulse{{Watts: 420, Duration: 80 * time.Millisecond}}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(100 * time.Millisecond)
	for len(controller.Outputs(process.ChamberID)) < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	before := len(controller.Outputs(process.ChamberID))
	cycle.Abort("plasma unstable", now.Add(time.Second))
	waitContext, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err = cycle.WaitChildren(waitContext); err != nil {
		t.Fatal(err)
	}
	after := len(controller.Outputs(process.ChamberID))
	if after > before+1 {
		t.Fatalf("rf worker emitted %d pulses after abort", after-before)
	}
	if controller.Active(process.ChamberID) {
		t.Fatal("rf remained active after cycle abort")
	}
	if gases.Active(process.ChamberID) != "" {
		t.Fatal("gas line remained active after cycle abort")
	}
}
