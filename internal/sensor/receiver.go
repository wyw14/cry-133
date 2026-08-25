package sensor

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Receiver struct {
	mu       sync.Mutex
	clock    model.Clock
	buffer   *Buffer
	lastSeen map[string]time.Time
}

func NewReceiver(clock model.Clock, buffer *Buffer) (*Receiver, error) {
	if clock == nil || buffer == nil {
		return nil, errors.New("clock and buffer are required")
	}
	return &Receiver{clock: clock, buffer: buffer, lastSeen: map[string]time.Time{}}, nil
}

func (receiver *Receiver) Receive(sample Sample) error {
	if sample.ID.Empty() {
		sample.ID = model.NewIdentity("sample")
	}
	if sample.ObservedAt.IsZero() {
		sample.ObservedAt = receiver.clock.Now()
	}
	if err := sample.Validate(); err != nil {
		return err
	}
	receiver.mu.Lock()
	last := receiver.lastSeen[sample.SourceID]
	if !last.IsZero() && sample.ObservedAt.Before(last) {
		receiver.mu.Unlock()
		return errors.New("sensor sample arrived before the source watermark")
	}
	receiver.lastSeen[sample.SourceID] = sample.ObservedAt
	receiver.mu.Unlock()
	return receiver.buffer.Add(sample)
}

func (receiver *Receiver) Online(sourceID string, tolerance time.Duration) bool {
	receiver.mu.Lock()
	defer receiver.mu.Unlock()
	seen, ok := receiver.lastSeen[sourceID]
	if !ok {
		return false
	}
	return receiver.clock.Now().Sub(seen) <= tolerance
}

func (receiver *Receiver) Latest(chamberID, kind string) (Sample, bool) {
	return receiver.buffer.Latest(chamberID, kind)
}

func (receiver *Receiver) Samples(chamberID string) []Sample {
	return receiver.buffer.Chamber(chamberID)
}
