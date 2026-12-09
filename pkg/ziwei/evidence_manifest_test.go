package ziwei

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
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

func TestZiweiEvidenceHasAuthorityContract(t *testing.T) {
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
		if authority.Domain != "ziwei" {
			t.Fatalf("authority %s domain=%s, want ziwei", fact.ID, authority.Domain)
		}
	}
}

func TestZiweiSourcedPlacementEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	byID := make(map[string]evidence.Fact, len(evidenceManifest))
	for _, fact := range evidenceManifest {
		byID[fact.ID] = fact
	}
	for _, id := range []string{
		"ziwei.si_hua", "ziwei.lu_cun", "ziwei.tian_kui_tian_yue",
		"ziwei.tian_ma", "ziwei.xiaoxian_start", "ziwei.da_xian_direction",
		"ziwei.ming_shen_zhu",
	} {
		fact, ok := byID[id]
		if !ok {
			t.Fatalf("missing evidence %s", id)
		}
		switch fact.Evidence.Kind {
		case evidence.KindClassicCore, evidence.KindClassicProjection:
		default:
			t.Fatalf("evidence %s kind=%s, want classic placement evidence", id, fact.Evidence.Kind)
		}
		if fact.Evidence.Source != "《紫微斗数全书》" || fact.Evidence.Chapter == "" || fact.Evidence.Quote == "" {
			t.Fatalf("evidence %s has incomplete classic source: %#v", id, fact.Evidence)
		}
	}
}

func TestZiweiStartIsSourcedClassicProjection(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	var start *evidence.Fact
	for i := range evidenceManifest {
		if evidenceManifest[i].ID == "ziwei.ziwei_start" {
			start = &evidenceManifest[i]
		}
	}
	if start == nil {
		t.Fatal("ziwei.ziwei_start evidence not found")
	}
	if start.Evidence.Kind != evidence.KindClassicProjection ||
		start.Evidence.Source != "《紫微斗数全书》" ||
		start.Evidence.ReviewStatus != "verified" {
		t.Fatalf("ziwei start evidence=%+v, want verified classic projection", start.Evidence)
	}
	if start.Evidence.Chapter == "" || start.Evidence.Quote == "" {
		t.Fatalf("ziwei start classic projection has incomplete source: %+v", start.Evidence)
	}
	tests := []struct {
		ju       JuShu
		lunarDay int
		want     int
	}{
		{JuWater, 1, 11},
		{JuWater, 2, 0},
		{JuWood, 1, 2},
		{JuMetal, 1, 9},
		{JuEarth, 1, 4},
		{JuFire, 1, 7},
	}
	for _, tt := range tests {
		if got := findZiwei(tt.ju, tt.lunarDay); got != tt.want {
			t.Fatalf("findZiwei(%d,%d)=%d, want %d", tt.ju, tt.lunarDay, got, tt.want)
		}
	}
}
