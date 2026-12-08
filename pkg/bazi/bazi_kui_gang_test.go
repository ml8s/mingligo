package bazi

import "testing"

func TestKuiGangEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(kuiGangSet) != 4 {
		t.Fatalf("kui gang pairs=%d, want 4", len(kuiGangSet))
	}
	if kuiGangEvidence.Kind != "classic_core" || kuiGangEvidence.ReviewStatus != "verified" {
		t.Fatalf("kui gang evidence kind/status=%q/%q", kuiGangEvidence.Kind, kuiGangEvidence.ReviewStatus)
	}
	if kuiGangEvidence.Source != "《三命通会》" || kuiGangEvidence.Quote == "" {
		t.Fatalf("kui gang evidence=%+v", kuiGangEvidence)
	}
}
