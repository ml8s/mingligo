package huangli

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/tianwen"
)

func TestHuangLiProvenance(t *testing.T) {
	day, err := QueryDate(tianwen.NewDate(2026, 6, 28), "wedding")
	if err != nil {
		t.Fatalf("QueryDate: %v", err)
	}
	if len(day.Provenance) != 8 {
		t.Fatalf("provenance facts=%d, want 8", len(day.Provenance))
	}
	for _, fact := range day.Provenance {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}
