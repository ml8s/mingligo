package bazi

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func TestSelfHeEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(selfHeSet) != 6 {
		t.Fatalf("self he pairs=%d, want 6", len(selfHeSet))
	}
	if selfHeEvidence.Kind != "classic_core" || selfHeEvidence.ReviewStatus != "verified" {
		t.Fatalf("self he evidence kind/status=%q/%q", selfHeEvidence.Kind, selfHeEvidence.ReviewStatus)
	}
	if selfHeEvidence.Source != "《三命通会》" || selfHeEvidence.Quote == "" {
		t.Fatalf("self he evidence=%+v", selfHeEvidence)
	}

	core := Core{}
	core.Pillars = [4]ganzhi.Zhu{
		{Gan: ganzhi.GanRen, Zhi: ganzhi.ZhiWu},
		{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiWu},
		{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
	}
	core.Gender = ganzhi.Male
	core.BirthYear = 1984
	core.YueLingSegment = YueLingSegment{MonthZhi: ganzhi.ZhiYin, Kind: YueLingFirstHalf}
	for i, pillar := range core.Pillars {
		core.NaYin[i] = ganzhi.NayinLabel(pillar.Gan, pillar.Zhi)
	}
	chart, err := ComputeChartFromCore(core)
	if err != nil {
		t.Fatalf("ComputeChartFromCore: %v", err)
	}
	if !chart.Nian.IsSelfHe || chart.Nian.SelfHeBasis == nil {
		t.Fatalf("壬午 should carry self-he basis: %+v", chart.Nian)
	}
	if chart.Shi.IsSelfHe || chart.Shi.SelfHeBasis != nil {
		t.Fatalf("甲子 should not carry self-he basis: %+v", chart.Shi)
	}
}
