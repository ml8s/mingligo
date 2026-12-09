package liuyao

import (
	"testing"
	"time"
)

func TestLiuYaoProvenance(t *testing.T) {
	chart, err := ComputeChart(time.Date(2026, 6, 28, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, YongShiYao, [6]int{7, 8, 7, 8, 7, 8})
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	if len(chart.Provenance) != 8 {
		t.Fatalf("provenance facts=%d, want 8", len(chart.Provenance))
	}
	for _, fact := range chart.Provenance {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}
