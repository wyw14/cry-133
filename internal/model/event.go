package model

import (
	"encoding/json"
	"errors"
	"time"
)

type Event struct {
	ID          Identity        `json:"id"`
	Sequence    uint64          `json:"sequence"`
	AggregateID string          `json:"aggregate_id"`
	Type        string          `json:"type"`
	At          time.Time       `json:"at"`
	Payload     json.RawMessage `json:"payload"`
}

func NewEvent(aggregateID, eventType string, payload any, at time.Time) (Event, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	event := Event{
		ID:          NewIdentity("event"),
		AggregateID: aggregateID,
		Type:        eventType,
		At:          at.UTC(),
		Payload:     encoded,
	}
	return event, event.Validate()
}

func (event Event) Validate() error {
	var failures []error
	if event.ID.Empty() {
		failures = append(failures, errors.New("event id is required"))
	}
	if event.AggregateID == "" {
		failures = append(failures, errors.New("aggregate id is required"))
	}
	if event.Type == "" {
		failures = append(failures, errors.New("event type is required"))
	}
	if event.At.IsZero() {
		failures = append(failures, errors.New("event time is required"))
	}
	if len(event.Payload) == 0 {
		failures = append(failures, errors.New("event payload is required"))
	}
	return errors.Join(failures...)
}

func DecodeEvent[T any](event Event) (T, error) {
	var value T
	if err := event.Validate(); err != nil {
		return value, err
	}
	if err := json.Unmarshal(event.Payload, &value); err != nil {
		return value, err
	}
	return value, nil
}

type Incident struct {
	ID          Identity  `json:"id"`
	OperationID Identity  `json:"operation_id"`
	Severity    string    `json:"severity"`
	Component   string    `json:"component"`
	Message     string    `json:"message"`
	At          time.Time `json:"at"`
}

func NewIncident(operationID Identity, component, severity, message string, at time.Time) Incident {
	return Incident{
		ID:          NewIdentity("incident"),
		OperationID: operationID,
		Severity:    severity,
		Component:   component,
		Message:     message,
		At:          at.UTC(),
	}
}
