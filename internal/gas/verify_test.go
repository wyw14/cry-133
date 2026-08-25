package gas

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type switchPermit struct{}

func (switchPermit) PermitPurge(string) error {
	return nil
}

func TestChemistrySwitchWaitsForIsolationAndPurge(t *testing.T) {
	clock := model.FixedClock{Value: time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)}
	manifold, err := NewManifold(clock,
		Line{ID: "cf4-main", Gas: "CF4", Generation: 1},
		Line{ID: "o2-main", Gas: "O2", Generation: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := NewCoordinator(manifold, switchPermit{})
	if err != nil {
		t.Fatal(err)
	}
	if err = coordinator.Activate("etch-a", "cf4-main", 45); err != nil {
		t.Fatal(err)
	}
	if err = coordinator.Switch("etch-a", "o2-main", 18); err != nil {
		t.Fatal(err)
	}
	events := coordinator.Events()
	purgeIndex := -1
	openIndex := -1
	for index, event := range events {
		if event == "purge:cf4-main" {
			purgeIndex = index
		}
		if event == "open:o2-main" {
			openIndex = index
		}
	}
	if purgeIndex < 0 || openIndex < 0 || openIndex <= purgeIndex {
		t.Fatalf("next gas opened before purge proof: %v", events)
	}
	oldLine, _ := manifold.Line("cf4-main")
	newLine, _ := manifold.Line("o2-main")
	if oldLine.State != LineClosed || newLine.State != LineFlowing {
		t.Fatalf("unexpected line states: old=%+v new=%+v", oldLine, newLine)
	}
}
