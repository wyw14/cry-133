package sensor

import (
	"errors"
	"math"

	"github.com/wyw14/cry-133/internal/model"
)

func PressureEvidence(sample Sample) (model.Evidence, error) {
	if err := sample.Validate(); err != nil {
		return model.Evidence{}, err
	}
	if sample.Kind != "pressure" && sample.Kind != "pressure_corrected" {
		return model.Evidence{}, errors.New("pressure sample is required")
	}
	evidence := model.NewEvidence(model.EvidencePressure, sample.ChamberID, sample.WaferID, sample.Revision, sample.Generation, sample.ObservedAt)
	evidence.SourceID = sample.SourceID
	evidence.CommandEpoch = sample.CommandEpoch
	evidence.Value = sample.Value
	evidence.Attributes["measurement_kind"] = sample.Kind
	return evidence, nil
}

func CorrectPressure(raw Sample, offset, scale float64) (Sample, error) {
	if err := raw.Validate(); err != nil {
		return Sample{}, err
	}
	if raw.Kind != "pressure" {
		return Sample{}, errors.New("raw pressure sample is required")
	}
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return Sample{}, errors.New("pressure correction scale is invalid")
	}
	corrected := raw
	corrected.ID = model.NewIdentity("sample")
	corrected.SourceID = raw.SourceID + ":corrected"
	corrected.Kind = "pressure_corrected"
	corrected.Value = (raw.Value + offset) * scale
	return corrected, nil
}

func OpticalEvidence(sample Sample) (model.Evidence, error) {
	if err := sample.Validate(); err != nil {
		return model.Evidence{}, err
	}
	if sample.Kind != "optical_emission" {
		return model.Evidence{}, errors.New("optical emission sample is required")
	}
	evidence := model.NewEvidence(model.EvidenceEndpoint, sample.ChamberID, sample.WaferID, sample.Revision, sample.Generation, sample.ObservedAt)
	evidence.SourceID = sample.SourceID
	evidence.Value = sample.Value
	return evidence, nil
}

func GasEvidence(sample Sample) (model.Evidence, error) {
	if err := sample.Validate(); err != nil {
		return model.Evidence{}, err
	}
	if sample.Kind != "gas_flow" {
		return model.Evidence{}, errors.New("gas flow sample is required")
	}
	evidence := model.NewEvidence(model.EvidenceGas, sample.ChamberID, sample.WaferID, sample.Revision, sample.Generation, sample.ObservedAt)
	evidence.SourceID = sample.SourceID
	evidence.Value = sample.Value
	return evidence, nil
}
