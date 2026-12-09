package ziwei

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// ComputeChart computes a complete紫微命盘 from an already-resolved lunar time
// and gender. Timezone, lunar reference, and date validity belong to the
// caller's projection; this entry does not re-derive the calendar. Use
// ComputeChartWithBasis when resolving a standard-time input.
// computeChartFromLunarTime assembles a chart from a caller-resolved lunar
// time. It deliberately does not re-validate the calendar reference.

func computeChartFromLunarTime(lt tianwen.LunarTime, gender ganzhi.Gender) Chart {
	nianGan := Gan(((lt.Year-4)%10+10)%10 + 1)
	nianZhi := Zhi(((lt.Year-4)%12+12)%12 + 1)
	shiZhi := Zhi(lt.Shichen)

	// Reconstruct minimal Bazi for computeChart

	bz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.Gan(nianGan), Zhi: ganzhi.Zhi(nianZhi)},
		Shi:  ganzhi.Zhu{Zhi: ganzhi.Zhi(shiZhi)},
	}

	chart := computeChart(bz, lt)
	chart.BirthYear = lt.Year
	chart.Gender = gender
	chart.KouJing = ChartSchool{
		LeapMonth: "first_fifteen_days_current_month_next_fifteen_days_following_month",
		Source:    "iztro_compatible",
		SiHua:     "quanshu_common",
	}
	// LunarMonth/LunarDay 已在 computeChart 内设置（含闰月调整），不覆盖

	chart.NianZhi = nianZhi
	chart = buildChartDetail(chart)
	chart.MingZhu = starName(soulStar(chart.GongWei[0].Zhi))
	chart.ShenZhu = starName(bodyStar(nianZhi))
	chart = fillChartAreas(chart)
	return chart
}

// ComputeChart is the standard-time entry for new callers. The default lunar
// basis is the local astronomical calendar, which aligns each locality.
func ComputeChart(
	standard time.Time,
	longitude float64,
	gender ganzhi.Gender,
) (Chart, error) {
	if err := gender.Validate(); err != nil {
		return Chart{}, fmt.Errorf("ziwei: %w", err)
	}
	if err := tianwen.CheckLongitude(longitude); err != nil {
		return Chart{}, err
	}
	return computeChartWithBasis(standard, longitude, gender, tianwen.LunarBasisLocalAstronomical)
}

// ComputeChartWithBasis is ComputeChart with an explicit lunar basis.
func ComputeChartWithBasis(
	standard time.Time,
	longitude float64,
	gender ganzhi.Gender,
	basis tianwen.LunarBasis,
) (Chart, error) {
	if err := gender.Validate(); err != nil {
		return Chart{}, fmt.Errorf("ziwei: %w", err)
	}
	return computeChartWithBasis(standard, longitude, gender, basis)
}

func computeChartWithBasis(
	standard time.Time,
	longitude float64,
	gender ganzhi.Gender,
	basis tianwen.LunarBasis,
) (Chart, error) {

	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return Chart{}, err
	}
	if err := Load(); err != nil {
		return Chart{}, err
	}
	loc := standard.Location()
	projector, err := tianwen.NewLunarProjector(basis, loc)
	if err != nil {
		return Chart{}, err
	}
	lunarDate := projector.Lunar(standard)
	shichen := tianwen.ShichenFromStandard(standard, longitude)
	lunar := tianwen.LunarTime{
		Year:    lunarDate.Year,
		Month:   lunarDate.Month,
		Day:     lunarDate.Day,
		Leap:    lunarDate.Leap,
		Shichen: shichen,
	}
	// The projector already validated the civil-date projection, so validating
	// the resulting lunar date again would repeat expensive new-moon and
	// leap-month work.
	chart := computeChartFromLunarTime(lunar, gender)
	provenance, err := evidenceFacts(
		"ziwei.natal_placement", "ziwei.si_hua", "ziwei.ziwei_start",
		"ziwei.lu_cun", "ziwei.tian_kui_tian_yue", "ziwei.tian_ma",
		"ziwei.main_brightness", "ziwei.minor_brightness", "ziwei.xiaoxian_start",
		"ziwei.da_xian_direction", "ziwei.ming_shen_zhu", "ziwei.zhou_yi_borrowing",
	)
	if err != nil {
		return Chart{}, err
	}
	chart.Provenance = provenance
	return chart, nil
}
