package gas

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

type LineState string

const (
	LineClosed   LineState = "closed"
	LineFlowing  LineState = "flowing"
	LinePurging  LineState = "purging"
	LineIsolated LineState = "isolated"
)

type Line struct {
	ID         string    `json:"id"`
	Gas        string    `json:"gas"`
	State      LineState `json:"state"`
	FlowSCCM   float64   `json:"flow_sccm"`
	Generation uint64    `json:"generation"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (line Line) Validate() error {
	if line.ID == "" || line.Gas == "" {
		return errors.New("gas line id and chemistry are required")
	}
	if line.FlowSCCM < 0 || line.Generation == 0 {
		return errors.New("gas line flow or generation is invalid")
	}
	switch line.State {
	case LineClosed, LineFlowing, LinePurging, LineIsolated:
		return nil
	default:
		return fmt.Errorf("gas line state %q is invalid", line.State)
	}
}

type Manifold struct {
	mu     sync.RWMutex
	clock  model.Clock
	lines  map[string]Line
	events []string
}

func NewManifold(clock model.Clock, lines ...Line) (*Manifold, error) {
	if clock == nil {
		return nil, errors.New("clock is required")
	}
	manifold := &Manifold{clock: clock, lines: map[string]Line{}}
	for _, line := range lines {
		if line.Generation == 0 {
			line.Generation = 1
		}
		if line.State == "" {
			line.State = LineClosed
		}
		if err := line.Validate(); err != nil {
			return nil, err
		}
		manifold.lines[line.ID] = line
	}
	return manifold, nil
}

func (manifold *Manifold) mutate(lineID, action string, change func(*Line)) error {
	manifold.mu.Lock()
	defer manifold.mu.Unlock()
	line, ok := manifold.lines[lineID]
	if !ok {
		return fmt.Errorf("gas line %s not found", lineID)
	}
	change(&line)
	line.UpdatedAt = manifold.clock.Now()
	if err := line.Validate(); err != nil {
		return err
	}
	manifold.lines[lineID] = line
	manifold.events = append(manifold.events, action+":"+lineID)
	return nil
}

func (manifold *Manifold) Close(lineID string) error {
	return manifold.mutate(lineID, "close", func(line *Line) {
		line.State = LineClosed
		line.FlowSCCM = 0
	})
}

func (manifold *Manifold) Isolate(lineID string) error {
	return manifold.mutate(lineID, "isolate", func(line *Line) {
		line.State = LineIsolated
		line.FlowSCCM = 0
	})
}

func (manifold *Manifold) Purge(lineID string) error {
	return manifold.mutate(lineID, "purge", func(line *Line) {
		line.State = LinePurging
		line.FlowSCCM = 0
		line.Generation++
	})
}

func (manifold *Manifold) Open(lineID string, flow float64) error {
	if flow <= 0 {
		return errors.New("gas flow must be positive")
	}
	return manifold.mutate(lineID, "open", func(line *Line) {
		line.State = LineFlowing
		line.FlowSCCM = flow
	})
}

func (manifold *Manifold) Line(lineID string) (Line, bool) {
	manifold.mu.RLock()
	defer manifold.mu.RUnlock()
	line, ok := manifold.lines[lineID]
	return line, ok
}

func (manifold *Manifold) Lines() []Line {
	manifold.mu.RLock()
	defer manifold.mu.RUnlock()
	lines := make([]Line, 0, len(manifold.lines))
	for _, line := range manifold.lines {
		lines = append(lines, line)
	}
	sort.Slice(lines, func(left, right int) bool { return lines[left].ID < lines[right].ID })
	return lines
}

func (manifold *Manifold) Events() []string {
	manifold.mu.RLock()
	defer manifold.mu.RUnlock()
	return append([]string(nil), manifold.events...)
}
