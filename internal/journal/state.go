package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/wyw14/cry-133/internal/model"
)

type State struct {
	LastSequence uint64 `json:"last_sequence"`
	EventCount   int    `json:"event_count"`
	Digest       string `json:"digest"`
}

func Inspect(events []model.Event) (State, error) {
	hash := sha256.New()
	var previous uint64
	for index, event := range events {
		if err := event.Validate(); err != nil {
			return State{}, err
		}
		if index > 0 && event.Sequence != previous+1 {
			return State{}, errors.New("journal event sequence is not continuous")
		}
		encoded, err := json.Marshal(event)
		if err != nil {
			return State{}, err
		}
		if _, err := hash.Write(encoded); err != nil {
			return State{}, err
		}
		previous = event.Sequence
	}
	return State{LastSequence: previous, EventCount: len(events), Digest: hex.EncodeToString(hash.Sum(nil))}, nil
}

func Verify(reader Reader) (State, error) {
	if reader == nil {
		return State{}, errors.New("journal reader is required")
	}
	events, err := reader.ReadAll()
	if err != nil {
		return State{}, err
	}
	return Inspect(events)
}
