package bazi

import "testing"

func TestSanQiEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(sanQiPatternSets) != 3 {
		t.Fatalf("san qi patterns=%d, want 3", len(sanQiPatternSets))
	}
	if sanQiEvidence.Kind != "classic_core" || sanQiEvidence.ReviewStatus != "verified" {
		t.Fatalf("san qi evidence kind/status=%q/%q", sanQiEvidence.Kind, sanQiEvidence.ReviewStatus)
	}
	if sanQiEvidence.Source != "《渊海子平》" || sanQiEvidence.Quote == "" {
		t.Fatalf("san qi evidence=%+v", sanQiEvidence)
	}
}
