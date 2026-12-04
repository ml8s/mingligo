package bazi

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func TestResolveLiuRiTimeMatchesAlmanac(t *testing.T) {
	date := tianwen.NewDate(2026, 6, 4)
	got, err := resolveLiuRiTimeForDate(date)
	if err != nil {
		t.Fatalf("resolveLiuRiTimeForDate: %v", err)
	}
	want := tianwen.RiZhu(date.Time())
	if got.RiGan != want.Gan || got.RiZhi != want.Zhi {
		t.Fatalf("day pillar = %s%s, want %s%s",
			ganzhi.GanName(got.RiGan), ganzhi.ZhiName(got.RiZhi),
			ganzhi.GanName(want.Gan), ganzhi.ZhiName(want.Zhi))
	}
	if got.Date != date {
		t.Fatalf("date = %s, want %s", got.Date, date)
	}
}

func TestResolveLiuRiTimeRejectsInvalidDate(t *testing.T) {
	if _, err := resolveLiuRiTimeForDate(tianwen.NewDate(2026, 2, 30)); err == nil {
		t.Fatal("expected invalid date error")
	}
}

func TestNextLiuRiTimeAdvancesOneCivilDay(t *testing.T) {
	current, err := resolveLiuRiTimeForDate(tianwen.NewDate(2026, 6, 30))
	if err != nil {
		t.Fatal(err)
	}
	next, err := nextLiuRiTime(current)
	if err != nil {
		t.Fatal(err)
	}
	if next.Date != tianwen.NewDate(2026, 7, 1) {
		t.Fatalf("next date = %s, want 2026-07-01", next.Date)
	}

	prevIdx := ganzhi.SixtyCycleIndex(current.RiGan, current.RiZhi)
	nextIdx := ganzhi.SixtyCycleIndex(next.RiGan, next.RiZhi)
	if nextIdx != (prevIdx+1)%60 {
		t.Fatalf("day cycle index = %d, want %d", nextIdx, (prevIdx+1)%60)
	}
}

func TestNextLiuRiTimeAtAdvancesOneApparentSolarDay(t *testing.T) {
	// At longitude 18 this selector is just after LAST midnight. The next LAST
	// midnight is more than 24 standard hours away because EOT changes.
	at := time.Date(2024, 1, 1, 22, 52, 0, 0, time.UTC)
	current, err := resolveLiuRiTime(at, time.UTC, 18)
	if err != nil {
		t.Fatal(err)
	}
	next, err := nextLiuRiTime(current)
	if err != nil {
		t.Fatal(err)
	}

	if current.Date != tianwen.NewDate(2024, 1, 2) {
		t.Fatalf("current LAST date = %s, want 2024-01-02", current.Date)
	}
	if next.Date != current.Date.AddDays(1) {
		t.Fatalf("next LAST date = %s, want %s", next.Date, current.Date.AddDays(1))
	}
	prevIdx := ganzhi.SixtyCycleIndex(current.RiGan, current.RiZhi)
	nextIdx := ganzhi.SixtyCycleIndex(next.RiGan, next.RiZhi)
	if nextIdx != (prevIdx+1)%60 {
		t.Fatalf("day cycle index = %d, want %d", nextIdx, (prevIdx+1)%60)
	}
}

func TestResolveLiuNianTimeLichunBoundary(t *testing.T) {
	lichun := tianwen.SolarTermDate(2026, 315)

	before, err := resolveLiuNianTimeForDate(lichun.AddDays(-1))
	if err != nil {
		t.Fatal(err)
	}
	if before.LichunYear != 2025 || before.BoundaryDay {
		t.Fatalf("day before 立春 = %+v, want 2025 without boundary", before)
	}

	boundary, err := resolveLiuNianTimeForDate(lichun)
	if err != nil {
		t.Fatal(err)
	}
	if boundary.LichunYear != 2026 || !boundary.BoundaryDay {
		t.Fatalf("立春 day = %+v, want 2026 on boundary", boundary)
	}
	if boundary.Start != lichun {
		t.Fatalf("start = %s, want %s", boundary.Start, lichun)
	}

	after, err := resolveLiuNianTimeForDate(lichun.AddDays(1))
	if err != nil {
		t.Fatal(err)
	}
	if after.LichunYear != 2026 || after.BoundaryDay {
		t.Fatalf("day after 立春 = %+v, want 2026 without boundary", after)
	}
}

func TestResolveLiuNianTimeAtUsesExactLichun(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	lichun := tianwen.SolarTermTime(2024, 315)

	before, err := resolveLiuNianTime(lichun.Add(-time.Second), loc)
	if err != nil {
		t.Fatal(err)
	}
	if before.LichunYear != 2023 {
		t.Fatalf("before 立春 year = %d, want 2023", before.LichunYear)
	}

	after, err := resolveLiuNianTime(lichun, loc)
	if err != nil {
		t.Fatal(err)
	}
	if after.LichunYear != 2024 {
		t.Fatalf("at 立春 year = %d, want 2024", after.LichunYear)
	}
	if want := tianwen.DateOf(lichun.In(loc)); after.Start != want {
		t.Fatalf("start = %s, want %s", after.Start, want)
	}
}

func TestResolveLiuYueTimeAtUsesExactJie(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	jingzhe := tianwen.SolarTermTime(2024, 345)

	before, err := resolveLiuYueTime(jingzhe.Add(-time.Second), loc)
	if err != nil {
		t.Fatal(err)
	}
	after, err := resolveLiuYueTime(jingzhe, loc)
	if err != nil {
		t.Fatal(err)
	}
	if before.JieqiMonth != 1 || after.JieqiMonth != 2 {
		t.Fatalf("jieqi months = %d/%d, want 1/2", before.JieqiMonth, after.JieqiMonth)
	}
	if want := tianwen.DateOf(jingzhe.In(loc)); after.Start != want {
		t.Fatalf("start = %s, want %s", after.Start, want)
	}
}

func TestResolveLiuRiTimeAtUsesStandardDateAcrossDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// 00:30 EDT is 23:30 EST on the previous day.
	at := time.Date(2024, 7, 1, 4, 30, 0, 0, time.UTC)
	got, err := resolveLiuRiTime(at, ny, -74)
	if err != nil {
		t.Fatal(err)
	}
	standard := tianwen.StandardDate(at, ny)
	last := tianwen.ApparentSolarFromStandard(tianwen.StandardLocalTime(at, ny), -74)
	lastDate := tianwen.DateOf(last)
	if got.StandardDate != standard {
		t.Fatalf("local date = %s, want standard date %s", got.StandardDate, standard)
	}
	if got.Date != lastDate {
		t.Fatalf("ri date = %s, want LAST date %s", got.Date, lastDate)
	}
	zhu := tianwen.RiZhu(lastDate.Time())
	if got.RiGan != zhu.Gan || got.RiZhi != zhu.Zhi {
		t.Fatalf("ri zhu = %s%s, want %s%s", got.RiGan, got.RiZhi, zhu.Gan, zhu.Zhi)
	}
}

func TestComputeChartAtUsesStandardTimeAndLast(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2024, 7, 1, 4, 30, 0, 0, time.UTC)
	standard := tianwen.StandardLocalTime(at, ny)
	last := tianwen.ApparentSolarFromStandard(standard, -74)
	want, err := computeChartFromTimes(standard, last, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	got, err := ComputeChart(standard, -74, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ComputeChart differs from standard/LAST composition")
	}
}
