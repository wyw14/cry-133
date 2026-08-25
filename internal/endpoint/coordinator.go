package endpoint

import (
	"errors"
	"fmt"
	"sync"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/journal"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/wafer"
)

type RFStopper interface {
	Stop(chamberID string) error
}

type Coordinator struct {
	mu       sync.Mutex
	recorder *journal.Recorder
	release  *wafer.Release
	chambers *chamber.Coordinator
	rf       RFStopper
	windows  map[model.Identity]*Window
}

func NewCoordinator(recorder *journal.Recorder, release *wafer.Release, chambers *chamber.Coordinator, rf RFStopper) (*Coordinator, error) {
	if recorder == nil || release == nil || chambers == nil || rf == nil {
		return nil, errors.New("endpoint coordinator dependencies are required")
	}
	return &Coordinator{recorder: recorder, release: release, chambers: chambers, rf: rf, windows: map[model.Identity]*Window{}}, nil
}

func (coordinator *Coordinator) Bind(waferID model.Identity, window *Window) error {
	if waferID.Empty() || window == nil {
		return errors.New("wafer and endpoint window are required")
	}
	coordinator.mu.Lock()
	coordinator.windows[waferID] = window
	coordinator.mu.Unlock()
	return nil
}

func (coordinator *Coordinator) Window(waferID model.Identity) (*Window, bool) {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	window, ok := coordinator.windows[waferID]
	return window, ok
}

func (coordinator *Coordinator) Complete(process model.ProcessState, evidence model.Evidence, trace any) error {
	if evidence.Kind != model.EvidenceEndpoint || !evidence.SameCycle(process) {
		return errors.New("endpoint evidence does not belong to the process")
	}
	if _, err := coordinator.recorder.Record(process.OperationID.String(), "endpoint.trace", trace); err != nil {
		return fmt.Errorf("persist endpoint trace: %w", err)
	}
	if err := coordinator.release.MarkEndpointStored(process.WaferID); err != nil {
		return fmt.Errorf("mark endpoint durable: %w", err)
	}
	if _, err := coordinator.chambers.MarkEndpoint(process.ChamberID, evidence); err != nil {
		return fmt.Errorf("mark chamber endpoint: %w", err)
	}
	if err := coordinator.rf.Stop(process.ChamberID); err != nil {
		return fmt.Errorf("stop rf: %w", err)
	}
	if err := coordinator.release.Release(process.WaferID); err != nil {
		return fmt.Errorf("release wafer: %w", err)
	}
	return nil
}

func (coordinator *Coordinator) Released(waferID model.Identity) bool {
	return coordinator.release.IsReleased(waferID)
}

func MergeCycleResult(pumpErr, endpointErr error) error {
	return errors.Join(pumpErr, endpointErr)
}
