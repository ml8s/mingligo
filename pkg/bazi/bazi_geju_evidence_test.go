package bazi

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func TestGeJuRulesEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(geJuRules) != 8 {
		t.Fatalf("geju rules=%d, want 8", len(geJuRules))
	}
	for ss, rule := range geJuRules {
		if rule.Basis.Kind != "classic_projection" || rule.Basis.ReviewStatus != "verified" {
			t.Fatalf("%s basis kind/status=%q/%q", ss, rule.Basis.Kind, rule.Basis.ReviewStatus)
		}
		if rule.Basis.Source != "《子平真诠》" || rule.Basis.Chapter == "" || rule.Basis.Quote == "" {
			t.Fatalf("%s basis=%+v", ss, rule.Basis)
		}
	}
	if geJuEvidence != geJuRules[ganzhi.ShiShenZhengGuan].Basis {
		t.Fatal("geju table evidence differs from row evidence")
	}
}
