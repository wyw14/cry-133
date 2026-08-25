package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-133/internal/abatement"
	"github.com/wyw14/cry-133/internal/chamber"
	cleaning "github.com/wyw14/cry-133/internal/clean"
	"github.com/wyw14/cry-133/internal/gas"
	"github.com/wyw14/cry-133/internal/model"
	"github.com/wyw14/cry-133/internal/wafer"
)

type EquipmentView struct {
	Chambers        []chamber.State      `json:"chambers"`
	Wafers          []wafer.State        `json:"wafers"`
	Clean           []cleaning.State     `json:"clean"`
	AbatementLeases []abatement.Lease    `json:"abatement_leases"`
	AbatementUsed   int                  `json:"abatement_used"`
	AbatementLimit  int                  `json:"abatement_limit"`
	GasLines        []gas.Line           `json:"gas_lines"`
	Recipes         []string             `json:"recipes"`
	EvidenceKinds   []model.EvidenceKind `json:"evidence_kinds"`
	GasSensors      map[string]bool      `json:"gas_sensors"`
	RFOutputCounts  map[string]int       `json:"rf_output_counts"`
	ObservedAt      time.Time            `json:"observed_at"`
}

type Interlock struct {
	ChamberID string `json:"chamber_id"`
	Name      string `json:"name"`
	Satisfied bool   `json:"satisfied"`
	Detail    string `json:"detail"`
}

func (runtime *Runtime) Equipment() EquipmentView {
	used, limit := runtime.abatement.Usage()
	gasSensors := map[string]bool{}
	rfOutputs := map[string]int{}
	for _, line := range runtime.manifold.Lines() {
		gasSensors["mfc-"+line.ID] = runtime.GasOnline("mfc-" + line.ID)
	}
	for _, state := range runtime.chambers.States() {
		rfOutputs[state.ID] = runtime.RFOutputs(state.ID)
	}
	return EquipmentView{
		Chambers:        runtime.chambers.States(),
		Wafers:          runtime.wafers.States(),
		Clean:           runtime.clean.States(),
		AbatementLeases: runtime.abatement.Leases(),
		AbatementUsed:   used,
		AbatementLimit:  limit,
		GasLines:        runtime.manifold.Lines(),
		Recipes:         runtime.recipes.IDs(),
		EvidenceKinds:   model.AllEvidenceKinds(),
		GasSensors:      gasSensors,
		RFOutputCounts:  rfOutputs,
		ObservedAt:      runtime.clock.Now(),
	}
}

func (runtime *Runtime) Interlocks() []Interlock {
	states := runtime.chambers.States()
	interlocks := make([]Interlock, 0, len(states)*4)
	for _, state := range states {
		interlocks = append(interlocks,
			Interlock{ChamberID: state.ID, Name: "pressure_stable", Satisfied: state.PressureStable, Detail: fmt.Sprintf("epoch=%d", state.PressureCommand)},
			Interlock{ChamberID: state.ID, Name: "gas_stable", Satisfied: state.GasStable, Detail: runtime.gas.Active(state.ID)},
			Interlock{ChamberID: state.ID, Name: "abatement_owned", Satisfied: !state.AbatementLease.Empty(), Detail: state.AbatementLease.String()},
			Interlock{ChamberID: state.ID, Name: "rf_active", Satisfied: state.RFActive, Detail: fmt.Sprintf("phase=%s", state.Phase)},
		)
	}
	return interlocks
}

func (runtime *Runtime) CleanChamber(chamberID string, mode cleaning.Mode, recipeRevision uint64) (cleaning.State, error) {
	state, ok := runtime.chambers.State(chamberID)
	if !ok {
		return cleaning.State{}, fmt.Errorf("chamber %s not found", chamberID)
	}
	if !state.Phase.Terminal() || state.RFActive {
		return cleaning.State{}, errors.New("chamber must be terminal with rf off before cleaning")
	}
	if _, err := runtime.clean.Start(chamberID, mode); err != nil {
		return cleaning.State{}, err
	}
	_, err := runtime.clean.Complete(chamberID, recipeRevision)
	if err != nil {
		return cleaning.State{}, err
	}
	return runtime.clean.Season(chamberID)
}

func (runtime *Runtime) RecordBaseline(chamberID, recipeID string, recipeRevision uint64, lotID model.Identity, mean float64) error {
	_, err := runtime.cleanBaselines.Record(chamberID, recipeID, recipeRevision, lotID, mean)
	return err
}

func (runtime *Runtime) Baseline(chamberID, recipeID string, recipeRevision uint64) (string, error) {
	baseline, err := runtime.cleanBaselines.Select(chamberID, recipeID, recipeRevision)
	if err != nil {
		return "", err
	}
	return baseline.ID.String(), nil
}

func (runtime *Runtime) RecentEvents() []model.Event {
	return runtime.recorder.Recent()
}

func (runtime *Runtime) GasOnline(sourceID string) bool {
	return runtime.gasMonitor.Online(sourceID)
}

func (runtime *Runtime) RFOutputs(chamberID string) int {
	return len(runtime.rfController.Outputs(chamberID))
}
