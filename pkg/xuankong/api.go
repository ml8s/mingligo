// Package xuankong provides玄空风水 computation.
//
// Types
//
//	Chart, SanYuanYun
//
// Functions
//
//	ComputeChart(st time.Time, sitMountain int, faceMountain int) → (Chart, error)
package xuankong

import (
	"fmt"

	"time"

	"github.com/ml8s/mingligo/pkg/tianwen"
)

// ComputeChart derives the 立春 year from a standard time and computes the
// 玄空 chart.
func ComputeChart(standard time.Time, sitMountain, faceMountain int) (Chart, error) {
	if standard.UTC().Year() < 1864 || standard.UTC().Year() > 2200 {
		return Chart{}, fmt.Errorf(
			"year %d out of range (1864-2200)", standard.UTC().Year(),
		)
	}
	if sitMountain < 0 || sitMountain > 23 || faceMountain < 0 || faceMountain > 23 {
		return Chart{}, fmt.Errorf(
			"mountains must be within [0,23], got sit=%d face=%d", sitMountain, faceMountain,
		)
	}
	if (sitMountain+12)%24 != faceMountain {
		return Chart{}, fmt.Errorf(
			"face mountain must be opposite sit mountain by 12 mountains, got %d/%d",
			sitMountain, faceMountain,
		)
	}
	ly, err := tianwen.LichunYearFromInstant(standard)
	if err != nil {
		return Chart{}, err
	}
	if err := Load(); err != nil {
		return Chart{}, err
	}
	chart := computeChart(sitMountain, faceMountain, ly.Year)
	provenance, err := evidenceFacts(
		"xuankong.lower_plate_forward", "xuankong.four_situations",
		"xuankong.fu_yin_fan_yin", "xuankong.star_combinations",
		"xuankong.shou_shan_chu_sha",
	)
	if err != nil {
		return Chart{}, err
	}
	chart.Provenance = provenance
	return chart, nil
}
