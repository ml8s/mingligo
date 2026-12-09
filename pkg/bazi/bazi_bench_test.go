package bazi

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// Benchmarks guard the hot paths of the bazi domain: full chart assembly,
// cross-chart bonds, flow-year series, and 小运 series.

var benchCST = time.FixedZone("CST", 8*3600)

func benchChart(b *testing.B, year, month, day, hour int, longitude float64) Core {
	b.Helper()
	standard := time.Date(year, time.Month(month), day, hour, 0, 0, 0, benchCST)
	core, err := ComputeCore(standard, longitude, ganzhi.Male)
	if err != nil {
		b.Fatalf("compute core: %v", err)
	}
	return core
}

func BenchmarkComputeChart(b *testing.B) {
	standard := time.Date(1984, 2, 15, 8, 0, 0, 0, benchCST)
	solar := tianwen.ApparentSolarFromStandard(standard, 116.4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := computeChartFromTimes(standard, solar, ganzhi.Male); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkComputeBond(b *testing.B) {
	a := benchChart(b, 1984, 2, 15, 8, 116.4)
	bch := benchChart(b, 1986, 8, 20, 12, 121.5)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ComputeBond(a, bch); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkComputeLiuNian(b *testing.B) {
	core := benchChart(b, 1984, 2, 15, 8, 116.4)
	standard := time.Date(2026, 6, 15, 12, 0, 0, 0, benchCST)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ComputeLiuNianSeries(core, standard, benchCST, 10); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkComputeXiaoYun(b *testing.B) {
	core := benchChart(b, 1984, 2, 15, 8, 116.4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ComputeXiaoYunSeries(core, 10); err != nil {
			b.Fatal(err)
		}
	}
}
