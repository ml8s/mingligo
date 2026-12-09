package ziwei

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func TestPatternEvidenceContract(t *testing.T) {
	standard, _ := time.Parse(time.RFC3339, "1984-02-15T00:00:00Z")
	chart, err := ComputeChart(standard, 116.4, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	for _, pattern := range chart.Patterns {
		e := pattern.Evidence
		switch e.Kind {
		case "classic_core", "classic_projection":
			if e.ReviewStatus != "verified" || e.Source == "" || e.Quote == "" {
				t.Fatalf("%s classic evidence incomplete: %+v", pattern.Name, e)
			}
		case "product_projection":
			if e.ReviewStatus != "disclosed" ||
				e.Source != "MingliGo 产品事件简表" ||
				e.Quote == "" {
				t.Fatalf("%s product evidence unlabeled: %+v", pattern.Name, e)
			}
		default:
			t.Fatalf("%s invalid evidence kind %q", pattern.Name, e.Kind)
		}
	}
}

func TestDirectPatternEvidenceUsesCheckedPassages(t *testing.T) {
	direct := []struct {
		name    string
		chapter string
	}{
		{"紫府朝垣", "卷三·论诸星同垣各司所宜分别富贵贫贱夭寿第九十七"},
		{"日丽中天", "卷一·太微赋"},
		{"月朗天门", "卷一·定贵局第十七"},
		{"辅弼拱主", "卷一·定贵局第十七"},
		{"日月反背", "卷一·斗数准绳；卷三·看命总法"},
	}
	evidence := map[string]PatternEvidence{
		"紫府朝垣": ziFuChaoYuanEvidence,
		"日丽中天": riLiZhongTianEvidence,
		"月朗天门": yueLangTianMenEvidence,
		"辅弼拱主": fuBiGongZhuEvidence,
		"日月反背": riYueFanBeiEvidence,
	}
	for name, e := range evidence {
		if e.Kind != "classic_core" || e.Source != "《紫微斗数全书》" ||
			e.Chapter == "" || e.Quote == "" || e.ReviewStatus != "verified" {
			t.Fatalf("%s direct evidence incomplete: %+v", name, e)
		}
	}
	for _, item := range direct {
		if evidence[item.name].Chapter != item.chapter {
			t.Fatalf("%s chapter=%s, want %s", item.name, evidence[item.name].Chapter, item.chapter)
		}
	}
}

func TestFuBiGongZhuRequiresZiWeiAtMing(t *testing.T) {
	palaces := [12]Gong{}
	for i := range palaces {
		palaces[i] = makeGong(GongIndex(i), nil, nil)
	}
	palaces[0].Stars = []StarInfo{makeStar(TaiYang, "太阳", "")}
	palaces[4].Stars = []StarInfo{makeStar(ZuoFu, "左辅", "")}
	palaces[8].Stars = []StarInfo{makeStar(YouBi, "右弼", "")}

	if hasPattern(findPatterns(palaces), "辅弼拱主") {
		t.Fatal("辅弼拱主 fired without 紫微守命")
	}

	palaces[0].Stars = []StarInfo{makeStar(ZiWei, "紫微", "")}
	if !hasPattern(findPatterns(palaces), "辅弼拱主") {
		t.Fatal("辅弼拱主 did not fire for 紫微守命 with 辅弼拱照")
	}
}
