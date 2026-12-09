package bazi

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func pillarsCoreFromStrings(t *testing.T, pillars []string) Core {
	t.Helper()
	if len(pillars) != 4 {
		t.Fatalf("pillars = %d, want 4", len(pillars))
	}
	var core Core
	for index, pillar := range pillars {
		runes := []rune(pillar)
		gan, err := ganzhi.EncodeGan(string(runes[0]))
		if err != nil {
			t.Fatal(err)
		}
		zhi, err := ganzhi.EncodeZhi(string(runes[1]))
		if err != nil {
			t.Fatal(err)
		}
		core.Pillars[index] = ganzhi.Zhu{Gan: gan, Zhi: zhi}
		core.NaYin[index] = ganzhi.NayinLabel(gan, zhi)
	}
	core.Gender = ganzhi.Male
	core.BirthYear = 1984
	core.YueLingSegment = YueLingSegment{
		MonthZhi:     core.Pillars[1].Zhi,
		Kind:         YueLingFirstHalf,
		BoundaryTerm: "test-anchor",
	}
	return core
}

func assertStrings(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("strings = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("strings = %v, want %v", got, want)
		}
	}
}

func TestCoreIsNotMutatedByDerivedMethods(t *testing.T) {
	stgt := time.Time(time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)))
	st := tianwen.ApparentSolarFromCivil(
		time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, 8)
	chartVal, err := computeChartFromTimes(stgt, st, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	core := chartVal.Core()
	want := cloneCoreForBondTest(core)

	liuNianTime, err := resolveLiuNianTimeForDate(tianwen.NewDate(2026, 6, 15))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := computeLiuNianFromTime(core, liuNianTime); err != nil {
		t.Fatal(err)
	}
	liuYueTime, err := resolveLiuYueTime(tianwen.NewDate(2026, 6, 15).Time(), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := computeLiuYueFromTime(core, liuYueTime); err != nil {
		if _, err := computeLiuYueFromTime(core, liuYueTime); err != nil {
			t.Fatal(err)
		}
		if _, err := computeLiuRi(core.ToBazi(), LiuRiTime{Date: tianwen.NewDate(2026, 6, 15)}, nil, nil); err != nil {
			t.Fatal(err)
		}
		computeLiuShi(core.ToBazi(), resolveTestLiuShi(t, 2026, 6, 15, 12, 30), flowRefs{})
		computeXiaoYun(core.ToBazi(), core.Gender, 3)
		if _, err := ComputeBond(core, core); err != nil {
			t.Fatal(err)
		}
		computeXiaoYun(core.ToBazi(), core.Gender, 3)
		if _, err := ComputeBond(core, core); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(core, want) {
			t.Fatal("a derived method mutated Core")
		}
	}

	if !reflect.DeepEqual(core, want) {
		t.Fatal("a derived method mutated Core")
	}
}
