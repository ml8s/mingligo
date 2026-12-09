package ziwei

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func TestZiweiChartProvenance(t *testing.T) {
	standard := time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))
	chart, err := ComputeChart(standard, 116.4, ganzhi.Male)
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	if len(chart.Provenance) != 12 {
		t.Fatalf("provenance facts=%d, want 12", len(chart.Provenance))
	}
	for _, fact := range chart.Provenance {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}

func TestZiweiEvidenceManifestHasNoDuplicateIDs(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	seen := map[string]bool{}
	for _, fact := range evidenceManifest {
		if seen[fact.ID] {
			t.Fatalf("duplicate evidence id %s", fact.ID)
		}
		seen[fact.ID] = true
	}
}
