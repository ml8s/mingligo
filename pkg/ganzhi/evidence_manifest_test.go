package ganzhi

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestGanzhiEvidenceHasAuthorityContract(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	bundle := tables.evidence
	for _, fact := range bundle.Facts() {
		authority, ok, err := evidence.AuthorityFor(fact.ID)
		if err != nil {
			t.Fatalf("authorityFor(%s): %v", fact.ID, err)
		}
		if !ok {
			t.Fatalf("manifest fact %s is missing from authority registry", fact.ID)
		}
		if err := authority.CheckFact(fact); err != nil {
			t.Fatalf("authority contract for %s: %v", fact.ID, err)
		}
	}
	if got := len(bundle.Facts()); got != len(requiredEvidence) {
		t.Fatalf("manifest facts=%d, want %d", got, len(requiredEvidence))
	}
}

func TestGanzhiEvidenceRequired(t *testing.T) {
	if _, err := evidence.Load([]byte("[]"), requiredEvidence...); err == nil {
		t.Fatal("empty evidence manifest must fail")
	}
}
