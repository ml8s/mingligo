package liuyao

import (
	"strings"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestLiuYaoProvenance(t *testing.T) {
	chart, err := ComputeChart(time.Date(2026, 6, 28, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, YongShiYao, [6]int{7, 8, 7, 8, 7, 8})
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	if len(chart.Provenance) != 7 {
		t.Fatalf("provenance facts=%d, want 7", len(chart.Provenance))
	}
	for _, fact := range chart.Provenance {
		if err := fact.Validate(); err != nil {
			t.Fatalf("fact %s: %v", fact.ID, err)
		}
	}
}

func TestLiuYaoEvidenceHasAuthorityContract(t *testing.T) {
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

func TestLiuYaoPatternEvidenceHasAuthorityContract(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, fact := range evidenceBundle.Facts() {
		if !strings.HasPrefix(fact.ID, "liuyao.patterns.") {
			continue
		}
		authority, ok, err := evidence.AuthorityFor(fact.ID)
		if err != nil {
			t.Fatalf("AuthorityFor(%s): %v", fact.ID, err)
		}
		if !ok {
			t.Fatalf("manifest fact %s is missing from authority registry", fact.ID)
		}
		if err := authority.CheckFact(fact); err != nil {
			t.Fatalf("pattern authority contract for %s: %v", fact.ID, err)
		}
	}
}

func TestLiuYaoPatternEvidenceBinding(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	byID := make(map[string]evidence.Fact, len(evidenceBundle.Facts()))
	for _, fact := range evidenceBundle.Facts() {
		byID[fact.ID] = fact
	}
	for _, typ := range []PatternType{
		PatternXunKong, PatternYuePo, PatternFeiFu, PatternJinTui, PatternChongHe,
		PatternFanYin, PatternFuYin, PatternSuiGuiRuMu, PatternDuFa,
		PatternDuJing, PatternLiangXian,
	} {
		id, err := patternEvidenceID(typ)
		if err != nil {
			t.Fatalf("pattern evidence id for %s: %v", typ, err)
		}
		fact, ok := byID[id]
		if !ok {
			t.Fatalf("pattern %s references missing manifest id %s", typ, id)
		}
		pattern := newPattern(typ, "测试", 1, true)
		if pattern.Basis != fact.Evidence {
			t.Fatalf("pattern %s basis=%+v, want manifest evidence %+v", typ, pattern.Basis, fact.Evidence)
		}
		authority, ok, err := evidence.AuthorityFor(id)
		if err != nil || !ok {
			t.Fatalf("AuthorityFor(%s) ok=%v err=%v", id, ok, err)
		}
		if err := authority.CheckEvidence(pattern.Basis); err != nil {
			t.Fatalf("pattern %s authority evidence: %v", typ, err)
		}
	}
}

func TestLiuYaoSourcedPlacementEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	byID := make(map[string]evidence.Fact, len(evidenceBundle.Facts()))
	for _, fact := range evidenceBundle.Facts() {
		byID[fact.ID] = fact
	}
	for _, id := range []string{"liuyao.najia", "liuyao.palace_and_world", "liuyao.tomb_school"} {
		fact := byID[id]
		if fact.Evidence.Kind != evidence.KindClassicCore ||
			fact.Evidence.Source != "《增删卜易》" ||
			fact.Evidence.ReviewStatus != "verified" {
			t.Fatalf("evidence %s=%+v, want verified classic core from 《增删卜易》", id, fact.Evidence)
		}
		if fact.Evidence.Chapter == "" || fact.Evidence.Quote == "" {
			t.Fatalf("evidence %s has incomplete source", id)
		}
	}
	if !containsAll(byID["liuyao.najia"].Evidence.Quote, "乾金甲子外壬午", "兑金丁巳丁亥凭") {
		t.Fatal("najia quote does not cover the eight-palace table")
	}
	if !containsAll(byID["liuyao.palace_and_world"].Evidence.Quote, "八纯卦世在六爻", "应世隔二爻") {
		t.Fatal("palace/world quote does not cover shi/ying rules")
	}
	if !containsAll(byID["liuyao.tomb_school"].Evidence.Quote, "土水长生在申", "墓在辰") {
		t.Fatal("tomb quote does not cover water/earth same tomb")
	}
}

func containsAll(value string, needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(value, needle) {
			return false
		}
	}
	return true
}
