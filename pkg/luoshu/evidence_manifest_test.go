package luoshu

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestLuoshuEvidenceHasAuthorityContract(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	bundle := evidenceBundle
	for _, fact := range bundle.Facts() {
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
