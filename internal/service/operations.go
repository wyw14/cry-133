package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-133/internal/abatement"
	"github.com/wyw14/cry-133/internal/endpoint"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/rf"
	"github.com/wyw14/cry-133/internal/sensor"
	"github.com/wyw14/cry-133/internal/vacuum"
)

type StartRequest struct {
	ChamberID string `json:"chamber_id"`
	RecipeID  string `json:"recipe_id"`
}

type StartResult struct {
	Process       model.ProcessState `json:"process"`
	VacuumCommand vacuum.Command     `json:"vacuum_command"`
}

func (runtime *Runtime) StartOperation(ctx context.Context, request StartRequest) (StartResult, error) {
	if ctx == nil {
		return StartResult{}, errors.New("request context is required")
	}
	if request.ChamberID == "" || request.RecipeID == "" {
		return StartResult{}, errors.New("chamber and recipe are required")
	}
	if _, ok := runtime.chambers.State(request.ChamberID); !ok {
		return StartResult{}, fmt.Errorf("chamber %s not found", request.ChamberID)
	}
	process, err := runtime.lots.Start(ctx, request.ChamberID, request.RecipeID)
	if err != nil {
		return StartResult{}, err
	}
	if _, err = runtime.chambers.Assign(process); err != nil {
		runtime.lots.Abort(process.OperationID, err.Error())
		return StartResult{}, err
	}
	if _, err = runtime.wafers.Load(process); err != nil {
		runtime.lots.Abort(process.OperationID, err.Error())
		return StartResult{}, err
	}
	process, err = runtime.lots.Advance(process.OperationID, model.PhasePumping)
	if err != nil {
		return StartResult{}, err
	}
	command, err := runtime.vacuum.Begin(process, 65, 2.5)
	if err != nil {
		runtime.lots.Abort(process.OperationID, err.Error())
		return StartResult{}, err
	}
	return StartResult{Process: process, VacuumCommand: command}, nil
}

func (runtime *Runtime) RetryVacuum(operationID model.Identity) (vacuum.Command, error) {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return vacuum.Command{}, fmt.Errorf("operation %s not found", operationID)
	}
	return runtime.vacuum.Retry(process.ChamberID)
}

func (runtime *Runtime) Operations() []model.ProcessState {
	return runtime.lots.List()
}

func (runtime *Runtime) ConfirmPressure(operationID model.Identity, sources map[string]float64) (model.ProcessState, error) {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return model.ProcessState{}, fmt.Errorf("operation %s not found", operationID)
	}
	command, ok := runtime.vacuum.Active(process.ChamberID)
	if !ok {
		return model.ProcessState{}, errors.New("operation has no active vacuum command")
	}
	var evidence []model.Evidence
	for sourceID, value := range sources {
		sample := vacuum.NewPressureSample(process, command, sourceID, value, runtime.clock.Now())
		if err := runtime.vacuumSampler.Observe(sample); err != nil {
			return model.ProcessState{}, err
		}
		item, err := sensor.PressureEvidence(sample)
		if err != nil {
			return model.ProcessState{}, err
		}
		evidence = append(evidence, item)
		corrected, err := sensor.CorrectPressure(sample, 0, 1)
		if err != nil {
			return model.ProcessState{}, err
		}
		correctedEvidence, err := sensor.PressureEvidence(corrected)
		if err != nil {
			return model.ProcessState{}, err
		}
		evidence = append(evidence, correctedEvidence)
	}
	if err := runtime.chambers.Permit(process.ChamberID, evidence); err != nil {
		return model.ProcessState{}, err
	}
	return runtime.lots.Advance(operationID, model.PhaseStabilizing)
}

func (runtime *Runtime) StartPlasma(operationID model.Identity, capacity int) (abatement.Lease, error) {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return abatement.Lease{}, fmt.Errorf("operation %s not found", operationID)
	}
	recipe, ok := runtime.recipes.Get(process.RecipeID)
	if !ok {
		return abatement.Lease{}, errors.New("operation recipe is unavailable")
	}
	step, err := runtime.gasSteps.Freeze(operationID.String(), recipe, 0)
	if err != nil {
		return abatement.Lease{}, err
	}
	lineID := lineForGas(step.Step.Gas)
	if err := runtime.gas.Activate(process.ChamberID, lineID, step.Step.FlowSCCM); err != nil {
		return abatement.Lease{}, err
	}
	if err := runtime.gasMonitor.Confirm(process, "mfc-"+lineID, step.Step.FlowSCCM); err != nil {
		return abatement.Lease{}, err
	}
	if _, err := runtime.rfController.Prepare(process, step.Step.RFWatts); err != nil {
		return abatement.Lease{}, err
	}
	lease, err := runtime.plasmaGate.Start(process.ChamberID, process.OperationID, capacity)
	if err != nil {
		return abatement.Lease{}, err
	}
	if _, err := runtime.lots.Advance(operationID, model.PhasePlasma); err != nil {
		return abatement.Lease{}, err
	}
	cycle, ok := runtime.lots.Cycle(operationID)
	if !ok {
		return abatement.Lease{}, errors.New("operation cycle is unavailable")
	}
	pulses := []rf.Pulse{{Watts: step.Step.RFWatts, Duration: 3 * runtimePulseDuration(runtime)}}
	if err := runtime.rfRunner.Start(cycle, process.ChamberID, pulses); err != nil {
		return abatement.Lease{}, err
	}
	return lease, nil
}

func runtimePulseDuration(runtime *Runtime) time.Duration {
	if runtime == nil {
		return 20 * time.Millisecond
	}
	return 20 * time.Millisecond
}

func lineForGas(name string) string {
	switch name {
	case "CF4":
		return "cf4-main"
	case "CHF3":
		return "chf3-main"
	case "O2":
		return "o2-main"
	default:
		return name
	}
}

func (runtime *Runtime) CompleteEndpoint(operationID model.Identity, evidence model.Evidence, trace any) error {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return fmt.Errorf("operation %s not found", operationID)
	}
	if process.Phase != model.PhasePlasma && process.Phase != model.PhaseEndpoint {
		return fmt.Errorf("operation phase %s cannot complete endpoint", process.Phase)
	}
	if err := runtime.endpoint.Complete(process, evidence, trace); err != nil {
		return runtime.MergeCompletion(nil, err)
	}
	if process.Phase == model.PhasePlasma {
		if _, err := runtime.lots.Advance(operationID, model.PhaseEndpoint); err != nil {
			return err
		}
	}
	if _, err := runtime.lots.Advance(operationID, model.PhaseVenting); err != nil {
		return err
	}
	_, err := runtime.lots.Advance(operationID, model.PhaseComplete)
	return err
}

func (runtime *Runtime) BindEndpointWindow(operationID model.Identity, threshold float64, dwell, maxGap time.Duration) error {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return fmt.Errorf("operation %s not found", operationID)
	}
	window, err := endpoint.NewWindow(threshold, dwell, maxGap)
	if err != nil {
		return err
	}
	return runtime.endpoint.Bind(process.WaferID, window)
}

func (runtime *Runtime) ObserveEndpoint(operationID model.Identity, sourceID string, value float64) (bool, error) {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return false, fmt.Errorf("operation %s not found", operationID)
	}
	sample := sensor.Sample{
		ID:         model.NewIdentity("sample"),
		SourceID:   sourceID,
		Kind:       "optical_emission",
		ChamberID:  process.ChamberID,
		WaferID:    process.WaferID,
		Revision:   process.Revision,
		Generation: process.Generation,
		Value:      value,
		ObservedAt: runtime.clock.Now(),
	}
	return runtime.detector.Observe(process, sample)
}

func (runtime *Runtime) Abort(operationID model.Identity, reason string) (model.ProcessState, error) {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return model.ProcessState{}, fmt.Errorf("operation %s not found", operationID)
	}
	state, err := runtime.lots.Abort(operationID, reason)
	if err != nil {
		return model.ProcessState{}, err
	}
	runtime.rfIgnition.Stop(process.ChamberID)
	runtime.gas.ShutDown(process.ChamberID)
	if cycle, ok := runtime.lots.Cycle(operationID); ok {
		waitContext, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if waitErr := cycle.WaitChildren(waitContext); waitErr != nil {
			runtime.recordIncident(model.NewIncident(operationID, "rf", "warning", waitErr.Error(), runtime.clock.Now()))
		}
	}
	runtime.recordIncident(model.NewIncident(operationID, "service", "critical", reason, runtime.clock.Now()))
	return state, nil
}

func (runtime *Runtime) AdvanceGas(operationID model.Identity, lineID string, flow float64) error {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return fmt.Errorf("operation %s not found", operationID)
	}
	return runtime.gas.Switch(process.ChamberID, lineID, flow)
}

type EndpointWindowView struct {
	Reached bool          `json:"reached"`
	Span    time.Duration `json:"span"`
}

func (runtime *Runtime) EndpointWindow(operationID model.Identity) (EndpointWindowView, error) {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return EndpointWindowView{}, fmt.Errorf("operation %s not found", operationID)
	}
	window, ok := runtime.endpoint.Window(process.WaferID)
	if !ok {
		return EndpointWindowView{}, errors.New("operation has no endpoint window")
	}
	return EndpointWindowView{Reached: window.Reached(), Span: window.Span()}, nil
}

func (runtime *Runtime) ResetEndpointWindow(operationID model.Identity) error {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return fmt.Errorf("operation %s not found", operationID)
	}
	window, ok := runtime.endpoint.Window(process.WaferID)
	if !ok {
		return errors.New("operation has no endpoint window")
	}
	window.Reset()
	return nil
}

func (runtime *Runtime) CompleteEndpointSample(operationID model.Identity, sourceID string, value float64, trace any) error {
	process, ok := runtime.lots.Get(operationID)
	if !ok {
		return fmt.Errorf("operation %s not found", operationID)
	}
	sample := sensor.Sample{ID: model.NewIdentity("sample"), SourceID: sourceID, Kind: "optical_emission", ChamberID: process.ChamberID, WaferID: process.WaferID, Revision: process.Revision, Generation: process.Generation, Value: value, ObservedAt: runtime.clock.Now()}
	evidence, err := sensor.OpticalEvidence(sample)
	if err != nil {
		return err
	}
	return runtime.CompleteEndpoint(operationID, evidence, trace)
}
