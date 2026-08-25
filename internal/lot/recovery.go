package lot

import (
	"errors"

	"github.com/wyw14/cry-133/internal/journal"
	"github.com/wyw14/cry-133/internal/model"
)

type Recovery struct {
	manager *Manager
}

func NewRecovery(manager *Manager) (*Recovery, error) {
	if manager == nil {
		return nil, errors.New("lot manager is required")
	}
	return &Recovery{manager: manager}, nil
}

func (recovery *Recovery) Replay(reader journal.Reader) (journal.ReplayReport, error) {
	if reader == nil {
		return journal.ReplayReport{}, errors.New("lot recovery reader is required")
	}
	return journal.Replay(reader, recovery.manager)
}

func (recovery *Recovery) State(operationID model.Identity) (model.ProcessState, bool) {
	return recovery.manager.Get(operationID)
}

func (recovery *Recovery) Operations() []model.ProcessState {
	return recovery.manager.List()
}
