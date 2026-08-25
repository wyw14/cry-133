package endpoint

import (
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

func TestEndpointWindowBreaksOnSpectrometerGap(t *testing.T) {
	window, err := NewWindow(10, 10*time.Second, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	waferID := model.NewIdentity("wafer")
	sample := func(at time.Time) sensor.Sample {
		return sensor.Sample{ID: model.NewIdentity("sample"), SourceID: "oes-a", Kind: "optical_emission", ChamberID: "etch-a", WaferID: waferID, Revision: 1, Generation: 1, Value: 5, ObservedAt: at}
	}
	reached, err := window.Observe(sample(start))
	if err != nil || reached {
		t.Fatalf("first sample result reached=%v err=%v", reached, err)
	}
	reached, err = window.Observe(sample(start.Add(40 * time.Second)))
	if err != nil {
		t.Fatal(err)
	}
	if reached {
		t.Fatal("spectrometer outage counted toward endpoint dwell")
	}
	if window.Span() != 0 {
		t.Fatalf("endpoint dwell retained a gap span: %s", window.Span())
	}
}
