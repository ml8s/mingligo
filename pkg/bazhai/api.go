// Package bazhai provides八宅风水 computation.
//
// Types
//
//	Chart, MingGua
//
// Functions
//
//	ComputeChart(standard time.Time, gender Gender) → (Chart, error)
package bazhai

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// computeChartForYear assembles a chart from an already resolved 立春 year.
// Single-factor access stays internal; ComputeChart owns the standard-time
// public entry and loads the fail-closed evidence manifest.
func computeChartForYear(gender ganzhi.Gender, birthYear int) (Chart, error) {
	mg := computeMingGua(gender, birthYear)
	yearStars, err := computeYearStars(birthYear)
	if err != nil {
		return Chart{}, err
	}
	provenance, err := evidenceFacts(
		"bazhai.ming_gua_formula", "bazhai.east_west_groups", "bazhai.you_xing_patterns",
		"bazhai.you_xing_ratings", "bazhai.annual_purple_white",
	)
	if err != nil {
		return Chart{}, err
	}
	mingGuaEvidence, err := evidenceFacts("bazhai.ming_gua_formula", "bazhai.east_west_groups")
	if err != nil {
		return Chart{}, err
	}
	chart := Chart{
		MingGua:    mg,
		BaZhaiDirs: baZhaiDirectionsForGua(mg.Gua.Index),
		YearStars:  yearStars,
	}
	chart.MingGua.Provenance = mingGuaEvidence
	chart.Provenance = provenance
	return chart, nil
}

// ComputeChart derives the 立春 year from a standard time and
// computes the 八宅 chart. The 立春 boundary is an absolute instant, so the
// observer's timezone does not change the year.
func ComputeChart(standard time.Time, gender ganzhi.Gender) (Chart, error) {
	if err := gender.Validate(); err != nil {
		return Chart{}, fmt.Errorf("bazhai: %w", err)
	}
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
	return computeChartForYear(gender, ly.Year)
}
