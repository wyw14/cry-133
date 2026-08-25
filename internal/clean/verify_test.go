package clean

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/endpoint"
	"github.com/wyw14/cry-133/internal/journal"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
	"github.com/wyw14/cry-133/internal/wafer"
)

type cleanStopper struct{}

func (cleanStopper) Stop(string) error {
	return nil
}

func TestSeasoningRevisionInvalidatesEndpointBaseline(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := model.FixedClock{Value: now}
	appender := &journal.MemoryAppender{}
	recorder, _ := journal.NewRecorder(appender, clock, 8)
	waferRegistry, _ := wafer.NewRegistry(clock)
	release, _ := wafer.NewRelease(waferRegistry)
	chamberRegistry, _ := chamber.NewRegistry(clock, "etch-a")
	chambers, _ := chamber.NewCoordinator(chamberRegistry)
	endpointCoordinator, _ := endpoint.NewCoordinator(recorder, release, chambers, cleanStopper{})
	buffer, _ := sensor.NewBuffer(8)
	receiver, _ := sensor.NewReceiver(clock, buffer)
	baselines := endpoint.NewBaselines()
	detector, _ := endpoint.NewDetector(endpointCoordinator, baselines, receiver)
	registry, _ := NewRegistry(clock, "etch-a")
	coordinator, _ := NewCoordinator(registry, detector, clock)
	baselineCoordinator, _ := NewBaselineCoordinator(coordinator, baselines, clock)
	old, err := baselineCoordinator.Record("etch-a", "oxide-main", 1, model.NewIdentity("lot"), 15)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = coordinator.Start("etch-a", ModeDryClean); err != nil {
		t.Fatal(err)
	}
	if _, err = coordinator.Complete("etch-a", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = coordinator.Season("etch-a"); err != nil {
		t.Fatal(err)
	}
	if current, ok := baselines.Current("etch-a"); ok {
		t.Fatalf("baseline %s from seasoning revision %d survived chamber clean", current.ID, old.Key.SeasoningRevision)
	}
}
