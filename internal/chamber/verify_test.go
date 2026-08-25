package chamber

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

func TestChamberPermitRequiresIndependentPressureSources(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := model.FixedClock{Value: now}
	registry, err := NewRegistry(clock, "etch-a")
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := NewCoordinator(registry)
	if err != nil {
		t.Fatal(err)
	}
	process := model.NewProcess("etch-a", "oxide-main", 1, now)
	if _, err = coordinator.Assign(process); err != nil {
		t.Fatal(err)
	}
	raw := sensor.Sample{ID: model.NewIdentity("sample"), SourceID: "capacitance-a", Kind: "pressure", ChamberID: process.ChamberID, WaferID: process.WaferID, Revision: process.Revision, Generation: process.Generation, CommandEpoch: 1, Value: 65, ObservedAt: now}
	corrected, err := sensor.CorrectPressure(raw, 0.3, 0.99)
	if err != nil {
		t.Fatal(err)
	}
	rawEvidence, err := sensor.PressureEvidence(raw)
	if err != nil {
		t.Fatal(err)
	}
	correctedEvidence, err := sensor.PressureEvidence(corrected)
	if err != nil {
		t.Fatal(err)
	}
	if rawEvidence.SourceID != correctedEvidence.SourceID {
		t.Fatalf("derived pressure lost its physical source: raw=%s corrected=%s", rawEvidence.SourceID, correctedEvidence.SourceID)
	}
	if err := coordinator.Permit(process.ChamberID, []model.Evidence{rawEvidence, correctedEvidence}); err == nil {
		t.Fatal("raw and corrected pressure from one manometer satisfied two-source permit")
	}
}
