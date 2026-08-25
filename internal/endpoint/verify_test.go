package endpoint

import (
	"errors"
	"testing"
)

func TestCycleCompletionPreservesEndpointDetectorError(t *testing.T) {
	detectorFailure := errors.New("optical detector checksum mismatch")
	combined := MergeCycleResult(nil, detectorFailure)
	if !errors.Is(combined, detectorFailure) {
		t.Fatalf("endpoint detector failure was lost: %v", combined)
	}
	pumpFailure := errors.New("pumpdown timeout")
	combined = MergeCycleResult(pumpFailure, detectorFailure)
	if !errors.Is(combined, pumpFailure) || !errors.Is(combined, detectorFailure) {
		t.Fatalf("completion did not preserve both failures: %v", combined)
	}
}
