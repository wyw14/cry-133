package vacuum

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
)

func TestThrottleRetryRequiresCurrentPressureProof(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := model.FixedClock{Value: now}
	registry, err := chamber.NewRegistry(clock, "etch-a")
	if err != nil {
		t.Fatal(err)
	}
	chambers, err := chamber.NewCoordinator(registry)
	if err != nil {
		t.Fatal(err)
	}
	process := model.NewProcess("etch-a", "oxide-main", 1, now)
	if _, err = chambers.Assign(process); err != nil {
		t.Fatal(err)
	}
	controller, err := NewController(clock)
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := NewCoordinator(controller, chambers)
	if err != nil {
		t.Fatal(err)
	}
	first, err := coordinator.Begin(process, 65, 2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := coordinator.Retry(process.ChamberID)
	if err != nil {
		t.Fatal(err)
	}
	if second.Epoch == first.Epoch || second.ID == first.ID {
		t.Fatalf("retry reused command identity: first=%+v second=%+v", first, second)
	}
	late := model.NewEvidence(model.EvidencePressure, process.ChamberID, process.WaferID, process.Revision, process.Generation, now.Add(time.Second))
	late.SourceID = "capacitance-a"
	late.CommandEpoch = first.Epoch
	late.Value = first.TargetMTorr
	if err := coordinator.Accept(late); err == nil {
		t.Fatal("late pressure proof from the retired command was accepted")
	}
	state, _ := chambers.State(process.ChamberID)
	if state.PressureStable {
		t.Fatal("chamber became stable from the retired command")
	}
}
