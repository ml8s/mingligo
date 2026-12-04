package bazi

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func TestComputeYongshenEvidence_PresentsCandidatesAndStructure(t *testing.T) {
	stgt := time.Time(time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)))
	st := tianwen.ApparentSolarFromCivil(
		time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		116.4, 8,
	)
	chart, err := computeChartFromTimes(stgt, st, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	fuYi, tiaoHou, geJu := chart.FuYi, chart.TiaoHou, chart.GeJu

	validStrengths := map[string]bool{"身强": true, "身弱": true, "中和": true}
	if !validStrengths[fuYi.Strength] {
		t.Errorf("fuYi.Strength = %q", fuYi.Strength)
	}
	// wuxing_count and wang_shuai should be present
	if len(fuYi.WuxingCount) == 0 {
		t.Error("fuYi.WuxingCount is empty")
	}
	if len(fuYi.WangShuai) != 5 {
		t.Errorf("fuYi.WangShuai has %d elements, want 5", len(fuYi.WangShuai))
	}
	if fuYi.Strength != "中和" {
		for _, field := range []struct {
			name string
			val  string
		}{
			{"fuYi.Yong", string(fuYi.Yong)},
			{"fuYi.Xi", string(fuYi.Xi)},
			{"fuYi.Ji", string(fuYi.Ji)},
		} {
			if field.val == "" || field.val == string(NoCandidateWuxing) {
				t.Errorf("%s is empty: %q", field.name, field.val)
			}
		}
	}
	for _, field := range []struct{ name, val string }{
		{"TiaoHou.PrimaryWuxing", tiaoHou.PrimaryWuxing},
		{"TiaoHou.Season", tiaoHou.Season},
		{"GeJu.Pattern", string(geJu.Pattern)},
		{"GeJu.Usage", geJu.Usage},
	} {
		if field.val == "" {
			t.Errorf("%s is empty", field.name)
		}
	}
	if tiaoHou.SecondaryWuxing == "" {
		t.Error("TiaoHou.SecondaryWuxing is null for the 1984 baseline chart")
	}

	validUsages := map[string]bool{"顺用": true, "逆用": true}
	if !validUsages[geJu.Usage] {
		t.Errorf("GeJu.Usage = %q, want 顺用 or 逆用", geJu.Usage)
	}
}

func TestComputeGeJuYongShen_ShunYong(t *testing.T) {
	cb := Chart{
		Ri: Pillar{
			Zhu: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiYin},
		},
		Yue: Pillar{
			Zhu: ganzhi.Zhu{Gan: ganzhi.GanXin, Zhi: ganzhi.ZhiYou},
		},
		Nian: Pillar{Zhu: ganzhi.Zhu{Gan: ganzhi.GanGui, Zhi: ganzhi.ZhiSi}},
		Shi:  Pillar{Zhu: ganzhi.Zhu{Gan: ganzhi.GanRen, Zhi: ganzhi.ZhiShen}},
	}
	wc := map[ganzhi.Wuxing]int{ganzhi.WxMu: 1, ganzhi.WxJin: 2}
	result := computeGeJu(cb, wc)
	if result.Usage != "顺用" {
		t.Errorf("expected 顺用, got %s", result.Usage)
	}
	if result.Pattern != "正官格" {
		t.Errorf("expected 正官格, got %s", result.Pattern)
	}
}

func TestComputeGeJuYongShen_NiYong(t *testing.T) {
	cb := Chart{
		Ri: Pillar{
			Zhu: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiYin},
		},
		Yue: Pillar{
			Zhu: ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiShen},
		},
		Nian: Pillar{Zhu: ganzhi.Zhu{Gan: ganzhi.GanGui, Zhi: ganzhi.ZhiSi}},
		Shi:  Pillar{Zhu: ganzhi.Zhu{Gan: ganzhi.GanRen, Zhi: ganzhi.ZhiShen}},
	}
	wc := map[ganzhi.Wuxing]int{ganzhi.WxMu: 1, ganzhi.WxJin: 3, ganzhi.WxShui: 1}
	result := computeGeJu(cb, wc)
	if result.Usage != "逆用" {
		t.Errorf("expected 逆用, got %s", result.Usage)
	}
	if result.Pattern != "七杀格" {
		t.Errorf("expected 七杀格, got %s", result.Pattern)
	}
}
