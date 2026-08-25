package abatement

import (
	"testing"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
)

func newChamberCoordinator(t *testing.T) *chamber.Coordinator {
	t.Helper()
	registry, err := chamber.NewRegistry(model.FixedClock{}, "etch-a", "etch-b", "etch-c")
	if err != nil {
		t.Fatalf("chamber registry: %v", err)
	}
	coordinator, err := chamber.NewCoordinator(registry)
	if err != nil {
		t.Fatalf("chamber coordinator: %v", err)
	}
	return coordinator
}

// newProcess builds a minimal assignable process state for the given chamber so
// BindAbatement/Assign's owner check is satisfied without driving the full etch
// lifecycle.
func newProcess(chamberID string, phase model.Phase) model.ProcessState {
	return model.ProcessState{
		OperationID: model.NewIdentity("operation"),
		LotID:       model.NewIdentity("lot"),
		WaferID:     model.NewIdentity("wafer"),
		ChamberID:   chamberID,
		RecipeID:    "oxide-main",
		Revision:    1,
		Generation:  1,
		Phase:       phase,
	}
}
