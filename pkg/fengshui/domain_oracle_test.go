package fengshui

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

func loadFengshuiOracle(t *testing.T) struct {
	Mountains []struct {
		Index    int    `json:"index"`
		Name     string `json:"name"`
		Angle    int    `json:"angle"`
		Trigram  string `json:"gua"`
		YuanLong string `json:"yuan_long"`
		YinYang  string `json:"yin_yang"`
		Wuxing   string `json:"wuxing"`
	} `json:"mountains_24"`
	Annual []struct {
		Year    int    `json:"year"`
		RuZhong string `json:"ru_zhong"`
	} `json:"annual_flying_star_anchors"`
	Distribution map[string]int `json:"annual_distribution_1984"`
} {
	t.Helper()
	raw, err := os.ReadFile("../../tests/fixtures/domain_oracle/fengshui_core.json")
	if err != nil {
		t.Fatalf("read oracle: %v", err)
	}
	var doc struct {
		Mountains []struct {
			Index    int    `json:"index"`
			Name     string `json:"name"`
			Angle    int    `json:"angle"`
			Trigram  string `json:"gua"`
			YuanLong string `json:"yuan_long"`
			YinYang  string `json:"yin_yang"`
			Wuxing   string `json:"wuxing"`
		} `json:"mountains_24"`
		Annual []struct {
			Year    int    `json:"year"`
			RuZhong string `json:"ru_zhong"`
		} `json:"annual_flying_star_anchors"`
		Distribution map[string]int `json:"annual_distribution_1984"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode oracle: %v", err)
	}
	return doc
}

func TestDomainOracle_Mountains24(t *testing.T) {
	doc := loadFengshuiOracle(t)
	if len(doc.Mountains) != 24 {
		t.Fatalf("mountains = %d, want 24", len(doc.Mountains))
	}
	for _, want := range doc.Mountains {
		got := MountainAt(want.Index)
		wantTrigram, _ := luoshu.EncodeTrigram(want.Trigram)
		wantYuanLong, _ := encodeYuanLong(want.YuanLong)
		wantYinYang, _ := ganzhi.EncodeYinYang(want.YinYang)
		if got.Name != want.Name || got.Angle != want.Angle || got.Trigram != wantTrigram ||
			got.YuanLong != wantYuanLong || got.YinYang != wantYinYang || got.Element.String() != want.Wuxing {
			t.Fatalf("mount %d = %+v, want %+v", want.Index, got, want)
		}
	}
}

func TestDomainOracle_AnnualFlyingStars(t *testing.T) {
	doc := loadFengshuiOracle(t)
	for _, want := range doc.Annual {
		got, err := ComputeAnnualFlyingStars(want.Year)
		if err != nil {
			t.Fatalf("year %d: %v", want.Year, err)
		}
		if got.RuZhong != want.RuZhong {
			t.Errorf("year %d ru_zhong = %s, want %s", want.Year, got.RuZhong, want.RuZhong)
		}
	}
	board, err := ComputeAnnualFlyingStars(1984)
	if err != nil {
		t.Fatal(err)
	}
	if board.YearBoundary != "立春" {
		t.Fatalf("year_boundary = %s, want explicit lichun", board.YearBoundary)
	}
	if board.RuZhong != "七赤破军" {
		t.Fatalf("1984 ru_zhong = %s", board.RuZhong)
	}
	for _, got := range board.GongWei {
		key := strconv.Itoa(got.GongNum)
		want, ok := doc.Distribution[key]
		if !ok {
			t.Fatalf("unexpected palace %d", got.GongNum)
		}
		if got.Xing != want {
			t.Errorf("palace %d star = %d, want %d", got.GongNum, got.Xing, want)
		}
	}
}

func TestAnnualEvidenceHasAuthorityContract(t *testing.T) {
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
	board, err := ComputeAnnualFlyingStars(1984)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Provenance) != 1 || board.Provenance[0].ID != "fengshui.annual_purple_white" {
		t.Fatalf("annual provenance=%+v", board.Provenance)
	}
}
