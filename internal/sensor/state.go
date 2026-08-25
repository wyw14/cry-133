package sensor

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Sample struct {
	ID           model.Identity `json:"id"`
	SourceID     string         `json:"source_id"`
	Kind         string         `json:"kind"`
	ChamberID    string         `json:"chamber_id"`
	WaferID      model.Identity `json:"wafer_id"`
	Revision     uint64         `json:"revision"`
	Generation   uint64         `json:"generation"`
	CommandEpoch uint64         `json:"command_epoch"`
	Value        float64        `json:"value"`
	ObservedAt   time.Time      `json:"observed_at"`
}

func (sample Sample) Validate() error {
	var failures []error
	if sample.ID.Empty() || sample.SourceID == "" || sample.Kind == "" {
		failures = append(failures, errors.New("sample identity, source, and kind are required"))
	}
	if sample.ChamberID == "" || sample.WaferID.Empty() {
		failures = append(failures, errors.New("sample ownership is required"))
	}
	if sample.Revision == 0 || sample.Generation == 0 {
		failures = append(failures, errors.New("sample generation is required"))
	}
	if sample.ObservedAt.IsZero() {
		failures = append(failures, errors.New("sample time is required"))
	}
	return errors.Join(failures...)
}

type Buffer struct {
	mu      sync.RWMutex
	limit   int
	samples map[string][]Sample
}

func NewBuffer(limit int) (*Buffer, error) {
	if limit < 1 {
		return nil, errors.New("sample buffer limit must be positive")
	}
	return &Buffer{limit: limit, samples: map[string][]Sample{}}, nil
}

func (buffer *Buffer) Add(sample Sample) error {
	if err := sample.Validate(); err != nil {
		return err
	}
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	items := append(buffer.samples[sample.ChamberID], sample)
	if len(items) > buffer.limit {
		items = append([]Sample(nil), items[len(items)-buffer.limit:]...)
	}
	buffer.samples[sample.ChamberID] = items
	return nil
}

func (buffer *Buffer) Chamber(chamberID string) []Sample {
	buffer.mu.RLock()
	defer buffer.mu.RUnlock()
	items := append([]Sample(nil), buffer.samples[chamberID]...)
	sort.SliceStable(items, func(left, right int) bool {
		return items[left].ObservedAt.Before(items[right].ObservedAt)
	})
	return items
}

func (buffer *Buffer) Latest(chamberID, kind string) (Sample, bool) {
	items := buffer.Chamber(chamberID)
	for index := len(items) - 1; index >= 0; index-- {
		if items[index].Kind == kind {
			return items[index], true
		}
	}
	return Sample{}, false
}
