package ziwei

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func ziweiSeriesContext(t *testing.T) (FlowContext, time.Time, *time.Location) {
	t.Helper()
	standard, err := time.Parse(time.RFC3339, "1990-05-20T11:49:00+08:00")
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	chart, err := ComputeChart(standard, 116.4, ganzhi.Male)
	if err != nil {
		t.Fatal(err)
	}
	return chart.FlowContext(), standard, loc
}

func TestZiweiSeriesCapabilitiesReturnRequestedCounts(t *testing.T) {
	ctx, at, loc := ziweiSeriesContext(t)
	for _, count := range []int{1, 3} {
		liunian, err := ComputeLiuNianSeries(ctx, at, loc, count)
		if err != nil {
			t.Fatalf("liunian: %v", err)
		}
		if len(liunian) != count {
			t.Fatalf("liunian count=%d want=%d", len(liunian), count)
		}

		liuyue, err := ComputeLiuYueSeries(ctx, at, loc, count)
		if err != nil {
			t.Fatalf("liuyue: %v", err)
		}
		if len(liuyue) != count {
			t.Fatalf("liuyue count=%d want=%d", len(liuyue), count)
		}

		liuri, err := ComputeLiuRiSeries(ctx, at, loc, count)
		if err != nil {
			t.Fatalf("liuri: %v", err)
		}
		if len(liuri) != count {
			t.Fatalf("liuri count=%d want=%d", len(liuri), count)
		}

		liushi, err := ComputeLiuShiSeries(ctx, at, loc, 116.4, count)
		if err != nil {
			t.Fatalf("liushi: %v", err)
		}
		if len(liushi) != count {
			t.Fatalf("liushi count=%d want=%d", len(liushi), count)
		}
	}
}

func TestZiweiSeriesRejectsInvalidCounts(t *testing.T) {
	ctx, at, loc := ziweiSeriesContext(t)
	for _, count := range []int{0, -1, MaxSeriesCount + 1} {
		if _, err := ComputeLiuNianSeries(ctx, at, loc, count); err == nil {
			t.Fatalf("liunian count=%d accepted", count)
		}
		if _, err := ComputeLiuYueSeries(ctx, at, loc, count); err == nil {
			t.Fatalf("liuyue count=%d accepted", count)
		}
		if _, err := ComputeLiuRiSeries(ctx, at, loc, count); err == nil {
			t.Fatalf("liuri count=%d accepted", count)
		}
		if _, err := ComputeLiuShiSeries(ctx, at, loc, 116.4, count); err == nil {
			t.Fatalf("liushi count=%d accepted", count)
		}
	}
}

func TestZiweiSeriesMatchesAtomicStepOperators(t *testing.T) {
	ctx, at, loc := ziweiSeriesContext(t)
	count := 2

	p, err := tianwen.NewLunarProjector(tianwen.LunarBasisLocalAstronomical, loc)
	if err != nil {
		t.Fatal(err)
	}

	liunian, err := ComputeLiuNianSeries(ctx, at, loc, count)
	if err != nil {
		t.Fatal(err)
	}
	resolvedNian, err := resolveLiuNianTimeForDate(p, p.SelectorDate(at))
	if err != nil {
		t.Fatal(err)
	}
	if liunian[0].LiuMingZhi != ComputeLiuNianForYear(ctx, resolvedNian.LunarYear).LiuMingZhi {
		t.Fatal("liunian first item drifted")
	}
	nextNian, err := nextLiuNianTimeWith(p, resolvedNian)
	if err != nil {
		t.Fatal(err)
	}
	if liunian[1].LiuMingZhi != ComputeLiuNianForYear(ctx, nextNian.LunarYear).LiuMingZhi {
		t.Fatal("liunian second item drifted")
	}

	liuyue, err := ComputeLiuYueSeries(ctx, at, loc, count)
	if err != nil {
		t.Fatal(err)
	}
	resolvedYue, err := resolveLiuYueTimeForDate(p, p.SelectorDate(at))
	if err != nil {
		t.Fatal(err)
	}
	wantYue, err := computeLiuYueWith(ctx, resolvedYue.Lunar, p)
	if err != nil {
		t.Fatal(err)
	}
	if liuyue[0].Gan != wantYue.Gan || liuyue[0].Zhi != wantYue.Zhi || liuyue[0].MingGong != wantYue.MingGong {
		t.Fatal("liuyue first item drifted")
	}

	liuri, err := ComputeLiuRiSeries(ctx, at, loc, count)
	if err != nil {
		t.Fatal(err)
	}
	resolvedRi, err := resolveLiuRiTime(p, at, loc)
	if err != nil {
		t.Fatal(err)
	}
	wantRi, err := computeLiuRiWith(ctx, resolvedRi.Lunar, p)
	if err != nil {
		t.Fatal(err)
	}
	if liuri[0].Gan != wantRi.Gan || liuri[0].Zhi != wantRi.Zhi || liuri[0].MingGong != wantRi.MingGong {
		t.Fatal("liuri first item drifted")
	}

	liushi, err := ComputeLiuShiSeries(ctx, at, loc, 116.4, count)
	if err != nil {
		t.Fatal(err)
	}
	resolvedShi, err := resolveLiuShiTime(p, at, loc, 116.4)
	if err != nil {
		t.Fatal(err)
	}
	wantShi, err := computeLiuShiFromTimeWith(ctx, resolvedShi, p)
	if err != nil {
		t.Fatal(err)
	}
	if liushi[0].Gan != wantShi.Gan || liushi[0].Zhi != wantShi.Zhi || liushi[0].MingGong != wantShi.MingGong {
		t.Fatal("liushi first item drifted")
	}
}

func TestZiweiSeriesViewsCarryBoundaryFacts(t *testing.T) {
	ctx, at, loc := ziweiSeriesContext(t)
	liunian, err := ComputeLiuNianSeries(ctx, at, loc, 1)
	if err != nil {
		t.Fatal(err)
	}
	view := liunian[0].View()
	if view.NianJie.LunarYear == 0 {
		t.Fatal("liunian boundary missing")
	}
	if len(view.GongWei) != 12 {
		t.Fatalf("gong_wei count=%d want=12", len(view.GongWei))
	}
}
