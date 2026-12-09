package huangli

import (
	"strings"
	"testing"

	foundevidence "github.com/ml8s/mingligo/pkg/evidence"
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

func TestHuangLiShiChenEvidenceIsClassicProjection(t *testing.T) {
	facts, err := foundevidence.Load(evidenceJSON,
		"huangli.shi_chen",
	)
	if err != nil {
		t.Fatalf("load evidence: %v", err)
	}
	var got *foundevidence.Fact
	for i := range facts {
		if facts[i].ID == "huangli.shi_chen" {
			got = &facts[i]
			break
		}
	}
	if got == nil {
		t.Fatal("huangli.shi_chen evidence not found")
	}
	if got.Evidence.Kind != "classic_projection" ||
		got.Evidence.Source != "《钦定协纪辨方书》" ||
		got.Evidence.ReviewStatus != "verified" {
		t.Fatalf("shi_chen provenance = %+v, want verified classic projection from 《钦定协纪辨方书》", got.Evidence)
	}
	if got.Evidence.Chapter == "" || got.Evidence.Quote == "" {
		t.Fatalf("shi_chen classic projection requires chapter and quote: %+v", got.Evidence)
	}
}

func TestHuangLiPengZuEvidenceIsClassicCore(t *testing.T) {
	facts, err := foundevidence.Load(evidenceJSON, "huangli.peng_zu")
	if err != nil {
		t.Fatalf("load evidence: %v", err)
	}
	var got *foundevidence.Fact
	for i := range facts {
		if facts[i].ID == "huangli.peng_zu" {
			got = &facts[i]
			break
		}
	}
	if got == nil {
		t.Fatal("huangli.peng_zu evidence not found")
	}
	if got.Evidence.Kind != "classic_core" ||
		got.Evidence.Source != "《钦定协纪辨方书》" ||
		got.Evidence.ReviewStatus != "verified" {
		t.Fatalf("peng_zu provenance = %+v, want verified classic core from 《钦定协纪辨方书》", got.Evidence)
	}
	if got.Evidence.Chapter == "" || got.Evidence.Quote == "" {
		t.Fatalf("peng_zu classic core requires chapter and quote: %+v", got.Evidence)
	}
	for _, taboo := range []string{
		"甲不開倉", "乙不栽植", "丙不修竈", "丁不剃頭", "戊不受田", "己不破券",
		"庚不經絡", "辛不合醬", "壬不決水", "癸不詞訟",
		"子不問卜", "丑不冠帶", "寅不祭祀", "夘不穿井", "辰不哭泣", "巳不逺行",
		"午不苫蓋", "未不服藥", "申不安牀", "酉不㑹客", "戌不乞狗", "亥不嫁娶",
	} {
		if !strings.Contains(got.Evidence.Quote, taboo) {
			t.Fatalf("peng_zu quote %q missing taboo %q", got.Evidence.Quote, taboo)
		}
	}
}
