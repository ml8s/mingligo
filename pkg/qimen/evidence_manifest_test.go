package qimen

import (
	"testing"
	"time"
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
