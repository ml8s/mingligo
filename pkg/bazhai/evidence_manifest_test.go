package bazhai

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

func TestBazhaiProvenance(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	chart, err := ComputeChart(time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), ganzhi.Male)
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	if len(chart.Provenance) != 5 || len(chart.MingGua.Provenance) != 2 {
		t.Fatalf("chart facts=%d/%d, want 5/2", len(chart.Provenance), len(chart.MingGua.Provenance))
	}
	layout, err := ComputeLayout(luoshu.TrigramQian, luoshu.TrigramKun, luoshu.TrigramGen, luoshu.TrigramXun)
	if err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}
	if len(layout.Provenance) != 4 {
		t.Fatalf("layout facts=%d, want 4", len(layout.Provenance))
	}
	for _, fact := range append(chart.Provenance, append(chart.MingGua.Provenance, layout.Provenance...)...) {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}

func TestBazhaiEvidenceHasAuthorityContract(t *testing.T) {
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
		if authority.Domain != "bazhai" {
			t.Fatalf("authority %s domain=%s, want bazhai", fact.ID, authority.Domain)
		}
	}
}
