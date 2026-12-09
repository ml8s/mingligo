package bazi

import (
	"fmt"
	"time"
)

// MaxSeriesCount bounds the length of one flow-series request.
const MaxSeriesCount = 50

// ComputeLiuNianSeries computes a sequence of flow-year results.
func ComputeLiuNianSeries(core Core, standard time.Time, loc *time.Location, count int) ([]LiuNian, error) {
	if err := core.ValidateForFlow(); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	items := make([]LiuNian, 0, count)
	resolved, err := resolveLiuNianTime(standard, loc)
	if err != nil {
		return nil, err
	}
	for range count {
		item, err := computeLiuNianFromTime(core, resolved)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
		next, err := nextLiuNianTime(resolved, loc)
		if err != nil {
			return nil, err
		}
		resolved = next
	}
	return items, nil
}

// ComputeLiuYueSeries computes a sequence of flow-month results.
func ComputeLiuYueSeries(core Core, standard time.Time, loc *time.Location, count int) ([]LiuYue, error) {
	if err := core.ValidateForFlow(); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	items := make([]LiuYue, 0, count)
	resolved, err := resolveLiuYueTime(standard, loc)
	if err != nil {
		return nil, err
	}
	for range count {
		item, err := computeLiuYueFromTime(core, resolved)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
		next, err := nextLiuYueTime(resolved, loc)
		if err != nil {
			return nil, err
		}
		resolved = next
	}
	return items, nil
}

// ComputeLiuRiSeries computes a sequence of flow-day results.
func ComputeLiuRiSeries(core Core, standard time.Time, loc *time.Location, longitude float64, count int) ([]LiuRi, error) {
	if err := core.ValidateForFlow(); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	items := make([]LiuRi, 0, count)
	resolved, err := resolveLiuRiTime(standard, loc, longitude)
	if err != nil {
		return nil, err
	}
	for range count {
		item, err := computeLiuRiFromStandard(core, resolved.Standard, resolved.Location, longitude)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
		next, err := nextLiuRiTime(resolved)
		if err != nil {
			return nil, err
		}
		resolved = next
	}
	return items, nil
}

// ComputeLiuShiSeries computes a sequence of flow-hour results.
func ComputeLiuShiSeries(core Core, standard time.Time, loc *time.Location, longitude float64, count int) ([]LiuShi, error) {
	if err := core.ValidateForFlow(); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	items := make([]LiuShi, 0, count)
	resolved, err := resolveLiuShiTime(standard, loc, longitude)
	if err != nil {
		return nil, err
	}
	for range count {
		item, err := computeLiuShiFromStandard(core, resolved.Standard, resolved.Location, longitude)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
		next, err := nextLiuShiTime(resolved)
		if err != nil {
			return nil, err
		}
		resolved = next
	}
	return items, nil
}

// ComputeXiaoYunSeries computes minor fortune sequences for both schools.
func ComputeXiaoYunSeries(core Core, count int) ([]XiaoYunSet, error) {
	if err := core.Validate(); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	return computeXiaoYun(core.ToBazi(), core.Gender, count), nil
}

func validateSeriesCount(count int) error {
	if count < 1 || count > MaxSeriesCount {
		return fmt.Errorf("count must be within [1,%d], got %d", MaxSeriesCount, count)
	}
	return nil
}
