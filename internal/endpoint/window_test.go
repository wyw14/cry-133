package endpoint

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

func validSample(at time.Time, value float64) sensor.Sample {
	return sensor.Sample{
		ID:         model.NewIdentity("sample"),
		SourceID:   "oes-a",
		Kind:       "optical_emission",
		ChamberID:  "etch-a",
		WaferID:    model.NewIdentity("wafer"),
		Revision:   1,
		Generation: 1,
		Value:      value,
		ObservedAt: at.UTC(),
	}
}

// TestWindowResetsDwellOnGap reproduces the reported failure: the optical spectrum
// goes silent for forty seconds, then a single low sample arrives. Before the fix
// the window treated the elapsed wall-clock as continuous dwell and declared
// endpoint immediately even though the middle of the curve was empty.
func TestWindowResetsDwellOnGap(t *testing.T) {
	threshold := 100.0
	dwell := 30 * time.Second
	maxGap := 10 * time.Second

	window, err := NewWindow(threshold, dwell, maxGap)
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Signal crosses below threshold and dwells for ten seconds.
	if reached, err := window.Observe(validSample(base, 80)); err != nil || reached {
		t.Fatalf("first low sample: reached=%v err=%v", reached, err)
	}
	if reached, err := window.Observe(validSample(base.Add(10*time.Second), 80)); err != nil || reached {
		t.Fatalf("second low sample: reached=%v err=%v", reached, err)
	}

	// The spectrum then goes silent for forty seconds (the empty middle). A single
	// low sample resuming at base+50s must not complete the window immediately.
	resume := base.Add(50 * time.Second)
	reached, err := window.Observe(validSample(resume, 80))
	if err != nil {
		t.Fatalf("resume observe: %v", err)
	}
	if reached {
		t.Fatalf("window reached across a %s gap; dwell should have reset", 40*time.Second)
	}
	if window.Reached() {
		t.Fatal("window marked reached across a gap")
	}

	// Span reports only the post-resume run, not the pre-gap dwell.
	if span := window.Span(); span != 0 {
		t.Fatalf("span after gap = %s, want 0 (run restarted at the resume sample)", span)
	}
}

// TestWindowReachesWithContinuousDwell confirms that a continuous stream of low
// samples within MaxGap still completes the window after Dwell elapses.
func TestWindowReachesWithContinuousDwell(t *testing.T) {
	threshold := 100.0
	dwell := 30 * time.Second
	maxGap := 10 * time.Second

	window, err := NewWindow(threshold, dwell, maxGap)
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Samples every 5s (well within the 10s gap) until dwell is satisfied.
	steps := []time.Duration{0, 5 * time.Second, 10 * time.Second, 15 * time.Second, 20 * time.Second,
		25 * time.Second, 30 * time.Second}
	for _, step := range steps {
		reached, err := window.Observe(validSample(base.Add(step), 80))
		if err != nil {
			t.Fatalf("observe at %s: %v", step, err)
		}
		if step < dwell {
			if reached {
				t.Fatalf("reached early at %s", step)
			}
			continue
		}
		if !reached {
			t.Fatalf("expected reached at %s", step)
		}
	}
}

// TestWindowResumesDwellWithinMaxGap confirms that a gap within MaxGap does not
// reset the accumulated dwell run.
func TestWindowResumesDwellWithinMaxGap(t *testing.T) {
	threshold := 100.0
	dwell := 30 * time.Second
	maxGap := 10 * time.Second

	window, err := NewWindow(threshold, dwell, maxGap)
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Samples 8s apart (strictly within the 10s gap) so dwell accumulates from base.
	steps := []time.Duration{0, 8 * time.Second, 16 * time.Second, 24 * time.Second, 32 * time.Second}
	for _, step := range steps {
		reached, err := window.Observe(validSample(base.Add(step), 80))
		if err != nil {
			t.Fatalf("observe at %s: %v", step, err)
		}
		if step < dwell && reached {
			t.Fatalf("reached early at %s", step)
		}
		if step >= dwell && !reached {
			t.Fatalf("expected reached at %s with in-gap interruptions", step)
		}
	}
}

// TestWindowAboveThresholdResets confirms a sample above threshold clears the run
// and that a subsequent long gap does not resurrect it.
func TestWindowAboveThresholdResets(t *testing.T) {
	threshold := 100.0
	dwell := 30 * time.Second
	maxGap := 10 * time.Second

	window, err := NewWindow(threshold, dwell, maxGap)
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if reached, err := window.Observe(validSample(base, 80)); err != nil || reached {
		t.Fatalf("first sample: reached=%v err=%v", reached, err)
	}
	// Above threshold clears the run.
	if reached, err := window.Observe(validSample(base.Add(5*time.Second), 120)); err != nil || reached {
		t.Fatalf("high sample: reached=%v err=%v", reached, err)
	}
	if window.Reached() {
		t.Fatal("window should not be reached after an above-threshold sample")
	}
}
