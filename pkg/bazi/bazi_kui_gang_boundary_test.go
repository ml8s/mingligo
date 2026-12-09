package bazi

import "testing"

func TestKuiGangIsDayPillarOnly(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	chart, err := ComputeChartFromCore(pillarsCoreFromStrings(t,
		[]string{"庚戌", "庚辰", "甲子", "壬申"}))
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	for name, pillar := range map[string]Pillar{
		"nian": chart.Nian, "yue": chart.Yue, "ri": chart.Ri, "shi": chart.Shi,
	} {
		if pillar.IsKuiGang || pillar.KuiGangBasis != nil {
			t.Fatalf("%s unexpectedly carries KuiGang: %+v", name, pillar)
		}
	}

	dayChart, err := ComputeChartFromCore(pillarsCoreFromStrings(t,
		[]string{"甲子", "丙寅", "庚辰", "壬申"}))
	if err != nil {
		t.Fatalf("compute day chart: %v", err)
	}
	if dayChart.Nian.IsKuiGang || dayChart.Yue.IsKuiGang || dayChart.Shi.IsKuiGang {
		t.Fatal("non-day pillar carried KuiGang")
	}
	if !dayChart.Ri.IsKuiGang || dayChart.Ri.KuiGangBasis == nil {
		t.Fatalf("day KuiGang fact/evidence = %v/%v", dayChart.Ri.IsKuiGang, dayChart.Ri.KuiGangBasis)
	}
	basis := *dayChart.Ri.KuiGangBasis
	if basis.Kind != "classic_core" || basis.ReviewStatus != "verified" ||
		basis.Source != "《三命通会》" || basis.Quote == "" {
		t.Fatalf("day KuiGang evidence = %+v", basis)
	}
}

func TestKuiGangBondUsesDayPillars(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	a := pillarsCoreFromStrings(t, []string{"甲子", "丙寅", "庚辰", "壬申"})
	b := pillarsCoreFromStrings(t, []string{"庚戌", "庚辰", "甲子", "壬申"})
	bond := mustComputeBond(t, a, b)
	if bond.ShenshaCross.KuiGang != (DayPillarPresence{A: true, B: false}) {
		t.Fatalf("KuiGang bond fact=%+v, want a-only day-pillar fact", bond.ShenshaCross.KuiGang)
	}
	if view := bond.View(); view.ShenshaCross.KuiGang.A != true || view.ShenshaCross.KuiGang.B != false {
		t.Fatalf("KuiGang bond view=%+v", view.ShenshaCross.KuiGang)
	}
}
