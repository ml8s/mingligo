package ziwei

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/tianwen"
)

// MaxSeriesCount bounds the length of one flow-series request.
const MaxSeriesCount = 50

// ComputeLiuNianSeries computes a sequence of flow-year results.
func ComputeLiuNianSeries(ctx FlowContext, standard time.Time, loc *time.Location, count int) ([]LiuNian, error) {
	if err := ctx.Validate(); err != nil {
		return nil, err
	}
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	p, err := tianwen.NewLunarProjector(tianwen.LunarBasisLocalAstronomical, loc)
	if err != nil {
		return nil, err
	}
	items := make([]LiuNian, 0, count)
	cursor := standard
	for range count {
		item, err := computeLiuNian(ctx, cursor, loc)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		resolved, err := resolveLiuNianTimeForDate(p, p.SelectorDate(cursor))
		if err != nil {
			return nil, err
		}
		next, err := nextLiuNianTimeWith(p, resolved)
		if err != nil {
			return nil, err
		}
		cursor = p.SelectorInstant(next.Start)
	}
	return items, nil
}

// ComputeLiuYueSeries computes a sequence of flow-month results.
func ComputeLiuYueSeries(ctx FlowContext, standard time.Time, loc *time.Location, count int) ([]LiuYue, error) {
	if err := ctx.Validate(); err != nil {
		return nil, err
	}
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	p, err := tianwen.NewLunarProjector(tianwen.LunarBasisLocalAstronomical, loc)
	if err != nil {
		return nil, err
	}
	items := make([]LiuYue, 0, count)
	cursor := standard
	for range count {
		item, err := computeLiuYue(ctx, cursor, loc)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		resolved, err := resolveLiuYueTimeForDate(p, p.SelectorDate(cursor))
		if err != nil {
			return nil, err
		}
		next, err := nextLiuYueTimeWith(p, resolved)
		if err != nil {
			return nil, err
		}
		cursor = p.SelectorInstant(next.Date)
	}
	return items, nil
}

// ComputeLiuRiSeries computes a sequence of flow-day results.
func ComputeLiuRiSeries(ctx FlowContext, standard time.Time, loc *time.Location, count int) ([]LiuRi, error) {
	if err := ctx.Validate(); err != nil {
		return nil, err
	}
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	items := make([]LiuRi, 0, count)
	cursor := standard
	for range count {
		item, err := computeLiuRi(ctx, cursor, loc)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		p, err := tianwen.NewLunarProjector(tianwen.LunarBasisLocalAstronomical, loc)
		if err != nil {
			return nil, err
		}
		resolved, err := resolveLiuRiTime(p, cursor, loc)
		if err != nil {
			return nil, err
		}
		next, err := nextLiuRiTimeWith(p, resolved)
		if err != nil {
			return nil, err
		}
		cursor = next.Standard.In(loc)
	}
	return items, nil
}

// ComputeLiuShiSeries computes a sequence of flow-hour results.
func ComputeLiuShiSeries(ctx FlowContext, standard time.Time, loc *time.Location, longitude float64, count int) ([]LiuShi, error) {
	if err := ctx.Validate(); err != nil {
		return nil, err
	}
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return nil, err
	}
	if err := validateSeriesCount(count); err != nil {
		return nil, err
	}
	if err := Load(); err != nil {
		return nil, err
	}
	items := make([]LiuShi, 0, count)
	cursor := standard
	for range count {
		item, err := computeLiuShi(ctx, cursor, loc, longitude)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		p, err := tianwen.NewLunarProjector(tianwen.LunarBasisLocalAstronomical, loc)
		if err != nil {
			return nil, err
		}
		resolved, err := resolveLiuShiTime(p, cursor, loc, longitude)
		if err != nil {
			return nil, err
		}
		next, err := nextLiuShiTimeWith(p, resolved)
		if err != nil {
			return nil, err
		}
		cursor = next.Standard.In(loc)
	}
	return items, nil
}

func validateSeriesCount(count int) error {
	if count < 1 || count > MaxSeriesCount {
		return fmt.Errorf("count must be within [1,%d], got %d", MaxSeriesCount, count)
	}
	return nil
}
