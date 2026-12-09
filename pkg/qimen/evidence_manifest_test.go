package qimen

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestQiMenProvenance(t *testing.T) {
	method, err := ResolveMethodWithOptions("", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("ResolveMethodWithOptions: %v", err)
	}
	chart, err := ComputeChartWithMethod(time.Date(2026, 6, 28, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, method)
	if err != nil {
		t.Fatalf("ComputeChartWithMethod: %v", err)
	}
	if len(chart.Provenance) != 9 {
		t.Fatalf("provenance facts=%d, want 9", len(chart.Provenance))
	}
	for _, fact := range chart.Provenance {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}

func TestQiMenEvidenceHasAuthorityContract(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, fact := range evidenceManifest {
		authority, ok, err := evidence.AuthorityFor(fact.ID)
		if err != nil {
			t.Fatalf("AuthorityFor(%s): %v", fact.ID, err)
		}
		if !ok {
			t.Fatalf("manifest fact %s is missing from authority registry", fact.ID)
		}
		wantStatus, ok := evidence.StatusForKind(fact.Evidence.Kind)
		if !ok {
			t.Fatalf("fact %s has unmapped evidence kind %s", fact.ID, fact.Evidence.Kind)
		}
		if authority.Status != wantStatus {
			t.Fatalf("authority %s status=%s, want %s", fact.ID, authority.Status, wantStatus)
		}
		if authority.Domain != "qimen" {
			t.Fatalf("authority %s domain=%s, want qimen", fact.ID, authority.Domain)
		}
	}
}
