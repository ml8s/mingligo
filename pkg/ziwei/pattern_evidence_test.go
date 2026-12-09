package ziwei

import (
	"strings"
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
		case "engine_model":
			if e.ReviewStatus != "disclosed" ||
				!strings.HasPrefix(e.Source, "MingliGo engine_model") {
				t.Fatalf("%s engine evidence unlabeled: %+v", pattern.Name, e)
			}
		default:
			t.Fatalf("%s invalid evidence kind %q", pattern.Name, e.Kind)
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
