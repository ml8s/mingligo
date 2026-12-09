package xuankong

import (
	"testing"
	"time"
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
