// Package bazhai provides八宅风水 computation.
//
// Types
//
//	Chart, MingGua, gua
//
// Functions
//
//	computeChartForYear(gender Gender, birthYear int) → Chart
//	ComputeChart(standard time.Time, gender Gender) → Chart
//	ComputeMingGua(gender Gender, birthYear int) → MingGua
package bazhai

import (
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// ComputeChart computes八宅命盘 from a 立春 birth year and gender.

func computeChartForYear(gender ganzhi.Gender, birthYear int) Chart {
	mg := computeMingGua(gender, birthYear)
	chart := Chart{
		MingGua:    mg,
		BaZhaiDirs: baZhaiDirectionsForGua(mg.Gua.Index),
		YearStars:  computeYearStars(birthYear),
	}
	chart.Provenance = evidenceFacts(
		"bazhai.ming_gua_formula", "bazhai.east_west_groups", "bazhai.you_xing_patterns",
		"bazhai.you_xing_ratings", "bazhai.annual_purple_white",
	)
	return chart
}

// ComputeChart derives the 立春 year from a standard time and
// computes the 八宅 chart. The 立春 boundary is an absolute instant, so the
// observer's timezone does not change the year.
func ComputeChart(standard time.Time, gender ganzhi.Gender) (Chart, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return Chart{}, err
	}
	ly, err := tianwen.LichunYearFromInstant(standard)
	if err != nil {
		return Chart{}, err
	}
	if err := Load(); err != nil {
		return Chart{}, err
	}
	chart := computeChartForYear(gender, ly.Year)
	return chart, nil
}
