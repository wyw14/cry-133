package journal

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type Recorder struct {
	mu       sync.RWMutex
	appender Appender
	clock    model.Clock
	recent   []model.Event
	limit    int
}

func NewRecorder(appender Appender, clock model.Clock, recentLimit int) (*Recorder, error) {
	if appender == nil || clock == nil {
		return nil, errors.New("appender and clock are required")
	}
	if recentLimit < 1 {
		return nil, errors.New("recent limit must be positive")
	}
	return &Recorder{appender: appender, clock: clock, limit: recentLimit}, nil
}

func (recorder *Recorder) Record(aggregateID, eventType string, payload any) (model.Event, error) {
	event, err := model.NewEvent(aggregateID, eventType, payload, recorder.clock.Now())
	if err != nil {
		return model.Event{}, err
	}
	persisted, err := recorder.appender.Append(event)
	if err != nil {
		return model.Event{}, fmt.Errorf("persist %s: %w", eventType, err)
	}
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	recorder.recent = append(recorder.recent, persisted)
	if len(recorder.recent) > recorder.limit {
		start := len(recorder.recent) - recorder.limit
		recorder.recent = append([]model.Event(nil), recorder.recent[start:]...)
	}
	return persisted, nil
}

func (recorder *Recorder) Recent() []model.Event {
	recorder.mu.RLock()
	defer recorder.mu.RUnlock()
	return append([]model.Event(nil), recorder.recent...)
}

type MemoryAppender struct {
	mu     sync.Mutex
	events []model.Event
}

func (appender *MemoryAppender) Append(event model.Event) (model.Event, error) {
	appender.mu.Lock()
	defer appender.mu.Unlock()
	event.Sequence = uint64(len(appender.events) + 1)
	if event.At.IsZero() {
		event.At = time.Now().UTC()
	}
	appender.events = append(appender.events, event)
	return event, nil
}

func (appender *MemoryAppender) ReadAll() ([]model.Event, error) {
	appender.mu.Lock()
	defer appender.mu.Unlock()
	return append([]model.Event(nil), appender.events...), nil
}
