package journal

import (
	"errors"
	"fmt"
	"sort"

	"github.com/wyw14/cry-133/internal/model"
)

type Projection interface {
	Apply(model.Event) error
}

type ReplayReport struct {
	FirstSequence uint64   `json:"first_sequence"`
	LastSequence  uint64   `json:"last_sequence"`
	Applied       int      `json:"applied"`
	Aggregates    []string `json:"aggregates"`
}

func Replay(reader Reader, projection Projection) (ReplayReport, error) {
	if reader == nil || projection == nil {
		return ReplayReport{}, errors.New("reader and projection are required")
	}
	events, err := reader.ReadAll()
	if err != nil {
		return ReplayReport{}, err
	}
	sort.SliceStable(events, func(left, right int) bool {
		return events[left].Sequence < events[right].Sequence
	})
	report := ReplayReport{}
	aggregates := map[string]struct{}{}
	var previous uint64
	for index, event := range events {
		if index > 0 && event.Sequence != previous+1 {
			return report, fmt.Errorf("journal sequence jumps from %d to %d", previous, event.Sequence)
		}
		if err := projection.Apply(event); err != nil {
			return report, fmt.Errorf("apply sequence %d: %w", event.Sequence, err)
		}
		if report.FirstSequence == 0 {
			report.FirstSequence = event.Sequence
		}
		report.LastSequence = event.Sequence
		report.Applied++
		aggregates[event.AggregateID] = struct{}{}
		previous = event.Sequence
	}
	for aggregate := range aggregates {
		report.Aggregates = append(report.Aggregates, aggregate)
	}
	sort.Strings(report.Aggregates)
	return report, nil
}

type MultiProjection []Projection

func (projections MultiProjection) Apply(event model.Event) error {
	var failures []error
	for _, projection := range projections {
		if projection == nil {
			continue
		}
		if err := projection.Apply(event); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
