package endpoint

import (
	"errors"
	"time"

	"github.com/wyw14/cry-133/internal/sensor"
)

type Window struct {
	Threshold float64
	Dwell     time.Duration
	MaxGap    time.Duration
	start     time.Time
	last      time.Time
	reached   bool
}

func NewWindow(threshold float64, dwell, maxGap time.Duration) (*Window, error) {
	if threshold < 0 || dwell <= 0 || maxGap <= 0 {
		return nil, errors.New("endpoint threshold, dwell, and gap are invalid")
	}
	return &Window{Threshold: threshold, Dwell: dwell, MaxGap: maxGap}, nil
}

func (window *Window) Observe(sample sensor.Sample) (bool, error) {
	if err := sample.Validate(); err != nil {
		return false, err
	}
	if sample.Kind != "optical_emission" {
		return false, errors.New("endpoint window requires optical emission")
	}
	if window.reached {
		return true, nil
	}
	// A gap beyond MaxGap carries no evidence that the signal stayed below threshold, so the dwell run restarts.
	if !window.last.IsZero() && sample.ObservedAt.Sub(window.last) > window.MaxGap {
		window.start = time.Time{}
	}
	window.last = sample.ObservedAt
	if sample.Value > window.Threshold {
		window.start = time.Time{}
		return false, nil
	}
	if window.start.IsZero() {
		window.start = sample.ObservedAt
		return false, nil
	}
	if sample.ObservedAt.Sub(window.start) >= window.Dwell {
		window.reached = true
	}
	return window.reached, nil
}

func (window *Window) Reset() {
	window.start = time.Time{}
	window.last = time.Time{}
	window.reached = false
}

func (window *Window) Reached() bool {
	return window.reached
}

func (window *Window) Span() time.Duration {
	if window.start.IsZero() || window.last.IsZero() {
		return 0
	}
	return window.last.Sub(window.start)
}
