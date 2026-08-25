package rf

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-133/internal/model"
)

type Recovery struct {
	mu         sync.Mutex
	controller *Controller
	owners     map[string]Command
	resumed    []string
}

func NewRecovery(controller *Controller) (*Recovery, error) {
	if controller == nil {
		return nil, errors.New("rf controller is required")
	}
	return &Recovery{controller: controller, owners: map[string]Command{}}, nil
}

func (recovery *Recovery) RestoreOwner(chamberID string, operationID, waferID model.Identity, generation uint64) error {
	if chamberID == "" || operationID.Empty() || waferID.Empty() || generation == 0 {
		return errors.New("rf recovery owner is incomplete")
	}
	recovery.mu.Lock()
	recovery.owners[chamberID] = Command{ChamberID: chamberID, OperationID: operationID, WaferID: waferID, Generation: generation}
	recovery.mu.Unlock()
	return nil
}

func (recovery *Recovery) Resume(chamberID string) error {
	recovery.mu.Lock()
	owner, ok := recovery.owners[chamberID]
	if !ok {
		recovery.mu.Unlock()
		return errors.New("rf recovery owner must be loaded before resume")
	}
	recovery.resumed = append(recovery.resumed, chamberID+":"+owner.OperationID.String())
	recovery.mu.Unlock()
	return nil
}

func (recovery *Recovery) Resumed() []string {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	return append([]string(nil), recovery.resumed...)
}
