package model

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

type EvidenceKind string

const (
	EvidencePressure EvidenceKind = "pressure"
	EvidenceGas      EvidenceKind = "gas"
	EvidenceRF       EvidenceKind = "rf"
	EvidenceEndpoint EvidenceKind = "endpoint"
	EvidenceClean    EvidenceKind = "clean"
	EvidenceAbate    EvidenceKind = "abatement"
)

type Evidence struct {
	ID           Identity          `json:"id"`
	Kind         EvidenceKind      `json:"kind"`
	SourceID     string            `json:"source_id"`
	ChamberID    string            `json:"chamber_id"`
	WaferID      Identity          `json:"wafer_id"`
	Revision     uint64            `json:"revision"`
	Generation   uint64            `json:"generation"`
	CommandEpoch uint64            `json:"command_epoch"`
	ObservedAt   time.Time         `json:"observed_at"`
	Value        float64           `json:"value"`
	Attributes   map[string]string `json:"attributes,omitempty"`
}

func NewEvidence(kind EvidenceKind, chamberID string, waferID Identity, revision, generation uint64, at time.Time) Evidence {
	return Evidence{
		ID:         NewIdentity("evidence"),
		Kind:       kind,
		ChamberID:  chamberID,
		WaferID:    waferID,
		Revision:   revision,
		Generation: generation,
		ObservedAt: at.UTC(),
		Attributes: map[string]string{},
	}
}

func (evidence Evidence) Validate() error {
	var failures []error
	if evidence.ID.Empty() {
		failures = append(failures, errors.New("evidence id is required"))
	}
	if evidence.Kind == "" {
		failures = append(failures, errors.New("evidence kind is required"))
	}
	if evidence.ChamberID == "" || evidence.WaferID.Empty() {
		failures = append(failures, errors.New("evidence ownership is required"))
	}
	if evidence.Revision == 0 || evidence.Generation == 0 {
		failures = append(failures, errors.New("evidence generation is required"))
	}
	return errors.Join(failures...)
}

func (evidence Evidence) SameCycle(state ProcessState) bool {
	return evidence.ChamberID == state.ChamberID &&
		evidence.WaferID == state.WaferID &&
		evidence.Revision == state.Revision &&
		evidence.Generation == state.Generation
}

func RequireKinds(state ProcessState, evidence []Evidence, required ...EvidenceKind) error {
	found := make(map[EvidenceKind]bool, len(required))
	for _, item := range evidence {
		if item.SameCycle(state) {
			found[item.Kind] = true
		}
	}
	var missing []string
	for _, kind := range required {
		if !found[kind] {
			missing = append(missing, string(kind))
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("cycle evidence missing: %v", missing)
	}
	return nil
}

func UniqueSources(evidence []Evidence) int {
	sources := make(map[string]struct{}, len(evidence))
	for _, item := range evidence {
		if item.SourceID != "" {
			sources[item.SourceID] = struct{}{}
		}
	}
	return len(sources)
}

func AllEvidenceKinds() []EvidenceKind {
	return []EvidenceKind{EvidencePressure, EvidenceGas, EvidenceRF, EvidenceEndpoint, EvidenceClean, EvidenceAbate}
}
