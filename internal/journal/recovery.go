package journal

import (
	"errors"

	"github.com/wyw14/cry-133/internal/model"
)

type RecoveryPlan struct {
	JournalState State         `json:"journal_state"`
	Events       []model.Event `json:"events"`
	Report       ReplayReport  `json:"report"`
}

func Plan(reader Reader) (RecoveryPlan, error) {
	if reader == nil {
		return RecoveryPlan{}, errors.New("recovery reader is required")
	}
	events, err := reader.ReadAll()
	if err != nil {
		return RecoveryPlan{}, err
	}
	state, err := Inspect(events)
	if err != nil {
		return RecoveryPlan{}, err
	}
	return RecoveryPlan{JournalState: state, Events: events}, nil
}
