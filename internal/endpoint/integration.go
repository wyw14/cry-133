package endpoint

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/sensor"
)

type Detector struct {
	coordinator *Coordinator
	baselines   *Baselines
	receiver    *sensor.Receiver
}

func NewDetector(coordinator *Coordinator, baselines *Baselines, receiver *sensor.Receiver) (*Detector, error) {
	if coordinator == nil || baselines == nil || receiver == nil {
		return nil, errors.New("endpoint coordinator, baselines, and receiver are required")
	}
	return &Detector{coordinator: coordinator, baselines: baselines, receiver: receiver}, nil
}

func (detector *Detector) Observe(process model.ProcessState, sample sensor.Sample) (bool, error) {
	if sample.WaferID != process.WaferID || sample.Revision != process.Revision || sample.Generation != process.Generation {
		return false, errors.New("optical sample belongs to another process generation")
	}
	if err := detector.receiver.Receive(sample); err != nil {
		return false, err
	}
	window, ok := detector.coordinator.Window(process.WaferID)
	if !ok {
		return false, fmt.Errorf("wafer %s has no endpoint window", process.WaferID)
	}
	return window.Observe(sample)
}

func (detector *Detector) Invalidate(chamberID string, seasoningRevision, recipeRevision uint64) int {
	return detector.baselines.Invalidate(chamberID, seasoningRevision, recipeRevision)
}

func (detector *Detector) Baselines() *Baselines {
	return detector.baselines
}
