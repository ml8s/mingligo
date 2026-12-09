package ziwei

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// xiaoXianStartIndex 小限起宫：生年支三合局定起宫索引（xiaoxian_rules.json）。
func xiaoXianStartIndex(nianZhi Zhi) int {
	if idx, ok := xiaoxianStartByBranch[nianZhi]; ok {
		return idx
	}
	return 0
}

// XiaoXianJie locates the flow lunar year for 小限.
type XiaoXianJie struct {
	StandardTime   string
	LunarYear      int
	LunarYearStart string
	LunarYearEnd   string
}

// XiaoXianItem is one year's 小限 palace fact. Machine coordinates
// (GongIdx/Zhi) and display projections (GongName via View) are separated;
// the resolved year boundary carries the lunar-year facts.
type XiaoXianItem struct {
	XuSui   int
	GongIdx GongIndex
	GongZhi Zhi
	NianJie XiaoXianJie
}

// ComputeXiaoXianSeries computes a sequence of 小限 palace facts, one per
// lunar year starting from the resolved lunar year of standard.
func ComputeXiaoXianSeries(ctx FlowContext, standard time.Time, loc *time.Location, count int) ([]XiaoXianItem, error) {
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
	items := make([]XiaoXianItem, 0, count)
	cursor := standard
	for range count {
		resolved, err := resolveLiuNianTimeForDate(p, p.SelectorDate(cursor))
		if err != nil {
			return nil, err
		}
		xuSui := resolved.LunarYear - ctx.Core.BirthYear + 1
		if xuSui < 1 {
			return nil, fmt.Errorf("xiaoxian: selector lunar year %d precedes birth year %d",
				resolved.LunarYear, ctx.Core.BirthYear)
		}
		gongIdx := xiaoXianPalace(xuSui, ctx.Core.NianZhi, ctx.Core.Gender, ctx.MingGongZhi)
		items = append(items, XiaoXianItem{
			XuSui:   xuSui,
			GongIdx: gongIdx,
			GongZhi: palaceZhi(gongIdx, ctx.MingGongZhi),
			NianJie: XiaoXianJie{
				StandardTime:   cursor.In(loc).Format(time.RFC3339Nano),
				LunarYear:      resolved.LunarYear,
				LunarYearStart: resolved.Start.String(),
				LunarYearEnd:   resolved.End.String(),
			},
		})
		next, err := nextLiuNianTimeWith(p, resolved)
		if err != nil {
			return nil, err
		}
		cursor = p.SelectorInstant(next.Start)
	}
	return items, nil
}

// xiaoXianPalace returns the GongIndex for a virtual age, given the natal
// year branch, gender, and ming palace branch. This is the inverse of the
// palace→ages mapping produced by anXingXiaoXian.
func xiaoXianPalace(xuSui int, nianZhi Zhi, gender ganzhi.Gender, mingZhi Zhi) GongIndex {
	ageIdx := xiaoXianStartIndex(nianZhi)
	i := (xuSui - 1) % 12
	var anXingIdx int
	if gender == Male {
		anXingIdx = (ageIdx + i) % 12
	} else {
		anXingIdx = (ageIdx - i + 12) % 12
	}
	return anXingIdxToPalace(anXingIdx, mingZhi)
}

// palaceZhi returns the earth branch of a GongIndex anchored at the ming
// palace branch.
func palaceZhi(gongIdx GongIndex, mingZhi Zhi) Zhi {
	mingZhiIdx := zhiToZhiIdx(mingZhi)
	zhiIdx := ((mingZhiIdx-int(gongIdx))%12 + 12) % 12
	return Zhi(zhiIdx + 1)
}

func anXingXiaoXian(nianZhi Zhi, gender ganzhi.Gender, count int, mingZhi Zhi) [12][]int {
	ageIdx := xiaoXianStartIndex(nianZhi)
	var result [12][]int
	for i := 0; i < 12; i++ {
		ages := make([]int, count)
		for j := 0; j < count; j++ {
			ages[j] = 12*j + i + 1
		}
		// 通过anXingIdx（经ageIdx偏移）确定实际放置位置
		var anXingIdx int
		if gender == Male {
			anXingIdx = (ageIdx + i) % 12
		} else {
			anXingIdx = (ageIdx - i + 12) % 12
		}
		// display坐标i映射到Mingli宫位：通过anXingIdx（经ageIdx偏移）确定实际放置位置
		placeIdx := (anXingIdx + 2) % 12
		palaceIndex := zhiIdxToPalaceIndex(zhiToZhiIdx(mingZhi), placeIdx)
		result[palaceIndex] = ages
	}
	return result
}
