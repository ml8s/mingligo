package xuankong

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestXuanKongProvenance(t *testing.T) {
	chart, err := ComputeChart(time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), 0, 12)
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	if len(chart.Provenance) != 5 {
		t.Fatalf("provenance facts=%d, want 5", len(chart.Provenance))
	}
	for _, fact := range chart.Provenance {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}

func TestXuanKongEvidenceHasAuthorityContract(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, fact := range evidenceBundle.Facts() {
		authority, ok, err := evidence.AuthorityFor(fact.ID)
		if err != nil {
			t.Fatalf("AuthorityFor(%s): %v", fact.ID, err)
		}
		if !ok {
			t.Fatalf("manifest fact %s is missing from authority registry", fact.ID)
		}
		if err := authority.CheckFact(fact); err != nil {
			t.Fatalf("authority contract for %s: %v", fact.ID, err)
		}
	}
}
