package fengshui

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestFengshuiEvidenceHasAuthorityContract(t *testing.T) {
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
