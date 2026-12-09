package qimen

import (
	"time"

	"github.com/ml8s/mingligo/pkg/tianwen"
)

func civilSolar(standard time.Time, longitude float64) (time.Time, time.Time, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return time.Time{}, time.Time{}, err
	}
	if err := tianwen.CheckLongitude(longitude); err != nil {
		return time.Time{}, time.Time{}, err
	}
	solar := tianwen.ApparentSolarFromStandard(standard, longitude)
	return standard, solar, nil
}

// ComputeChartWithMethod is the explicit-time entry for a catalog method.
func ComputeChartWithMethod(
	standard time.Time,
	longitude float64,
	method Method,
) (Chart, error) {
	gt, st, err := civilSolar(standard, longitude)
	if err != nil {
		return Chart{}, err
	}
	return computeChartWithMethod(gt, st, method)
}

// ComputeChartWithYongShenAndMethod is the explicit-time entry for the
// yong-shen analysis.
func ComputeChartWithYongShenAndMethod(
	standard time.Time,
	longitude float64,
	symbols []YongShenSymbol,
	birthDate BirthDate,
	method Method,
) (Chart, error) {
	if err := validateYongShenInput(symbols, birthDate); err != nil {
		return Chart{}, err
	}
	gt, st, err := civilSolar(standard, longitude)
	if err != nil {
		return Chart{}, err
	}
	return computeChartWithYongShenAndMethod(gt, st, symbols, birthDate, method)
}

// ComputeJinhanChart is the explicit-time entry for the Golden Mirror chart.
func ComputeJinhanChart(
	standard time.Time,
	longitude float64,
) (JinhanChart, error) {
	if err := Load(); err != nil {
		return JinhanChart{}, err
	}
	gt, st, err := civilSolar(standard, longitude)
	if err != nil {
		return JinhanChart{}, err
	}
	return computeJinhanChart(gt, st), nil
}
