package ziwei

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// xiaoxianFixture builds a chart and FlowContext for series testing.
func xiaoxianFixture(t *testing.T, lunarYear, lunarMonth, lunarDay, shichen int, gender ganzhi.Gender) (FlowContext, Chart) {
	t.Helper()
	lt := tianwen.LunarTime{Year: lunarYear, Month: lunarMonth, Day: lunarDay, Shichen: ganzhi.Zhi(shichen)}
	chart := computeChartFromLunarTime(lt, gender)
	return chart.FlowContext(), chart
}

func TestXiaoXianSeries_AgeOneIsBirthYear(t *testing.T) {
	ctx, _ := xiaoxianFixture(t, 2000, 7, 17, 2, ganzhi.Female)
	standard := time.Date(2000, 8, 1, 12, 0, 0, 0, time.UTC)
	items, err := ComputeXiaoXianSeries(ctx, standard, time.UTC, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("len = %d", len(items))
	}
	if items[0].XuSui != 1 {
		t.Fatalf("xu_sui = %d, want 1", items[0].XuSui)
	}
	if items[0].NianJie.LunarYear != 2000 {
		t.Fatalf("year = %d, want 2000", items[0].NianJie.LunarYear)
	}
}

func TestXiaoXianSeries_SequentialAges(t *testing.T) {
	ctx, _ := xiaoxianFixture(t, 2000, 7, 17, 2, ganzhi.Female)
	standard := time.Date(2000, 8, 1, 12, 0, 0, 0, time.UTC)
	items, err := ComputeXiaoXianSeries(ctx, standard, time.UTC, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 {
		t.Fatalf("len = %d", len(items))
	}
	for i, item := range items {
		wantAge := i + 1
		if item.XuSui != wantAge {
			t.Fatalf("item[%d].XuSui = %d, want %d", i, item.XuSui, wantAge)
		}
		if item.NianJie.LunarYear != 2000+i {
			t.Fatalf("item[%d].Year = %d, want %d", i, item.NianJie.LunarYear, 2000+i)
		}
	}
}

func TestXiaoXianSeries_InverseOfPalaceAges(t *testing.T) {
	// For each tested subject, verify that the series' year→palace mapping
	// is the inverse of the chart's palace→ages mapping.
	cases := []struct {
		y, m, d, s int
		gender     ganzhi.Gender
	}{
		{2000, 7, 17, 2, ganzhi.Female},
		{1984, 1, 1, 5, ganzhi.Male},
		{1981, 4, 23, 1, ganzhi.Female},
		{1994, 6, 25, 11, ganzhi.Male},
	}
	for i, tc := range cases {
		ctx, chart := xiaoxianFixture(t, tc.y, tc.m, tc.d, tc.s, tc.gender)
		// Use a mid-year date to guarantee the selector lands in the same
		// lunar year as the fixture (avoids lunar new year boundary issues).
		standard := time.Date(tc.y, 6, 15, 12, 0, 0, 0, time.UTC)
		count := 24 // cover two 12-year cycles
		items, err := ComputeXiaoXianSeries(ctx, standard, time.UTC, count)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		for _, item := range items {
			ages := chart.GongWei[item.GongIdx].Ages
			found := false
			for _, age := range ages {
				if age == item.XuSui {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("case %d: xu_sui %d not in palace %d ages %v",
					i, item.XuSui, item.GongIdx, ages)
			}
		}
	}
}

func TestXiaoXianSeries_ViewProjection(t *testing.T) {
	ctx, _ := xiaoxianFixture(t, 2000, 7, 17, 2, ganzhi.Female)
	standard := time.Date(2000, 8, 1, 12, 0, 0, 0, time.UTC)
	items, err := ComputeXiaoXianSeries(ctx, standard, time.UTC, 1)
	if err != nil {
		t.Fatal(err)
	}
	view := items[0].View()
	if view.GongName == "" {
		t.Fatal("gong_name missing")
	}
	if view.GongZhi == "" {
		t.Fatal("gong_zhi missing")
	}
	if view.NianJie.LunarYear != items[0].NianJie.LunarYear {
		t.Fatalf("nian_jie.lunar_year = %d, want %d", view.NianJie.LunarYear, items[0].NianJie.LunarYear)
	}
	if view.NianJie.LunarYearStart == "" {
		t.Fatal("lunar_year_start missing")
	}
}
