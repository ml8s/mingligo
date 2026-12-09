// Package bazi provides 八字 computation.
//
// Types
//
//	Chart, Core,
//	DaYunStep, DaYun,
//	Bond,
//	LiuNian, LiuYue, LiuRi, LiuShi,
//	XiaoYunZhu,
//	FuYiResult, TiaoHouResult, GeJuResult
package bazi

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// ComputeChart is the standard-time entry for new callers.
func ComputeChart(
	standard time.Time,
	longitude float64,
	gender ganzhi.Gender,
) (Chart, error) {
	if err := gender.Validate(); err != nil {
		return Chart{}, fmt.Errorf("bazi: %w", err)
	}
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return Chart{}, err
	}
	if err := tianwen.CheckLongitude(longitude); err != nil {
		return Chart{}, err
	}
	solar := tianwen.ApparentSolarFromStandard(standard, longitude)
	return computeChartFromTimes(standard, solar, gender)
}

// ComputeCore is the standard-time entry for derived-method callers.
func ComputeCore(
	standard time.Time,
	longitude float64,
	gender ganzhi.Gender,
) (Core, error) {
	if err := gender.Validate(); err != nil {
		return Core{}, fmt.Errorf("bazi: %w", err)
	}
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return Core{}, err
	}
	if err := tianwen.CheckLongitude(longitude); err != nil {
		return Core{}, err
	}
	solar := tianwen.ApparentSolarFromStandard(standard, longitude)
	return computeCoreFromTimes(standard, solar, gender)
}

// computeCoreFromTimes is the internal core primitive for already-projected times.
func computeCoreFromTimes(gt time.Time, st time.Time, gender ganzhi.Gender) (Core, error) {
	if err := Load(); err != nil {
		return Core{}, err
	}
	core, err := computeCore(gt, st, tianwen.ComputeBazi(gt, st), gender)
	if err != nil {
		return Core{}, err
	}
	return core, nil
}

// ComputeChartFromCore fills the complete chart from a narrow natal core. It
// loads the embedded tables first, so callers never observe silently empty
// 神煞 / 规则 tables regardless of load order.
func ComputeChartFromCore(core Core) (Chart, error) {
	if err := core.Validate(); err != nil {
		return Chart{}, err
	}
	if err := Load(); err != nil {
		return Chart{}, err
	}
	bz := core.ToBazi()
	analysis := analyzePillars(bz, core.Gender)
	chart := assembleChart(core, bz, analysis)
	chart = withDaYunRoots(chart, bz)
	chart = withChartExtra(chart, core)
	chart = withInteractions(chart, bz)
	chart = withYongshenEvidence(chart, core, analysis)
	chart = withDerivedFacts(chart)
	chart.ZiShiRule = "晚子时(23:00-24:00)日柱不变、时柱按次日日干起（lunar 约定）"
	return chart, nil
}

// withChartExtra derives the supplementary 三元 / 胎元 / 命宫 / 纳音 projections.
func withChartExtra(chart Chart, core Core) Chart {
	chart = withChartExtraFields(chart, core)
	chart.Zodiac = ganzhi.ZhiAnimal(core.ToBazi().Nian.Zhi)
	return chart
}

// withInteractions derives the complete stem/branch interaction groups.
func withInteractions(chart Chart, bz ganzhi.Bazi) Chart {
	detection := detectRelations(bz)
	chart.GuanXi = buildNatalRelationsFromDetection(bz, detection)
	return chart
}

// withYongshenEvidence derives fuYi/TiaoHou candidates and GeJu structure.
func withYongshenEvidence(chart Chart, core Core, analysis PillarAnalysis) Chart {
	chart.FuYi, chart.TiaoHou, chart.GeJu = computeYongShenEvidenceFromAnalysis(core, analysis, chart.GuanXi)
	chart.ShenShaSchool = ShenShaSchool{
		DualReference: []string{"天乙贵人", "桃花", "驿马", "华盖", "将星", "劫煞", "灾煞"},
		Policy:        "union_of_year_and_day_references",
	}
	return chart
}

// withDerivedFacts derives the read-only facts consumed by judgment layers.
func withDerivedFacts(chart Chart) Chart {
	var elementStates map[ganzhi.Wuxing]ElementState
	chart.TenGodStates, elementStates = computeTenGodStates(chart)
	chart.ElementStates = elementStateList(elementStates)
	chart.LuRoots = computeLuRoots(chart)
	facts := computeChartConclusions(chart)
	chart.GuanSha = GuanSha{QuQing: facts.OfficerKillingCleaned}
	chart.CaiKu = CaiKu{Xian: facts.WealthTombPresent, XingRuKu: facts.WealthStarInTomb}
	chart.GeJu.GeShenTou = facts.PatternGodTransparent
	chart.SpousePalaceState = spousePalaceState(chart)
	chart.DayBranchType = dayBranchType(chart)
	return chart
}

// computeChartFromTimes is the internal chart primitive for already-projected times.
// (年/月柱) and true-solar time (日/时柱).
func computeChartFromTimes(gt time.Time, st time.Time, gender ganzhi.Gender) (Chart, error) {
	core, err := computeCore(gt, st, tianwen.ComputeBazi(gt, st), gender)
	if err != nil {
		return Chart{}, err
	}
	return ComputeChartFromCore(core)
}

func withDaYunRoots(chart Chart, bz ganzhi.Bazi) Chart {
	if chart.DaYun == nil {
		return chart
	}
	natalHidden := natalHiddenStems(bz)
	daYun := *chart.DaYun
	daYun.Steps = append([]DaYunStep(nil), chart.DaYun.Steps...)
	for index := range daYun.Steps {
		step := &daYun.Steps[index]
		step.RootRefs = daYunRootRefs(ganzhi.Zhu{Gan: step.Gan, Zhi: step.Zhi}, natalHidden)
		rooted := len(step.RootRefs) > 0
		step.Rooted = &rooted
	}
	chart.DaYun = &daYun
	return chart
}

// computeLiuNianFromTime computes the year pillar from a resolved 立春 year.
func computeLiuNianFromTime(core Core, t LiuNianTime) (*LiuNian, error) {
	loc := t.Location
	if loc == nil {
		loc = time.UTC
	}
	cd := dayunStepForYear(core.DaYun, core.BirthYear, t.LichunYear)
	result, err := computeLiuNian(core.ToBazi(), t, cd)
	if err != nil {
		return nil, err
	}
	result.NianJie = LiuNianJie{
		StandardTime: t.Standard.In(loc).Format(time.RFC3339Nano),
		StartDate:    tianwen.StandardDate(t.Standard, loc).String(),
		LichunYear:   t.LichunYear,
		LichunStart:  t.Start.String(),
		LichunEnd:    t.End.String(),
		BoundaryDay:  t.BoundaryDay,
	}
	return result, nil
}

// computeLiuYueFromTime computes the month pillar from a resolved solar-term month.
func computeLiuYueFromTime(core Core, t LiuYueTime) (*LiuYue, error) {
	loc := t.Location
	if loc == nil {
		loc = time.UTC
	}
	nianForRefs, err := resolveLiuNianTimeForDate(tianwen.NewDate(t.LichunYear, 6, 15))
	if err != nil {
		return nil, err
	}
	dayForRefs := tianwen.RiZhu(t.Date.Time())
	refs, err := resolveFlowRefs(core, nianForRefs, ganzhi.Zhu{Gan: dayForRefs.Gan, Zhi: dayForRefs.Zhi})
	if err != nil {
		return nil, err
	}
	result, err := computeLiuYue(core.ToBazi(), t, refs)
	if err != nil {
		return nil, err
	}
	result.JieQi = LiuYueJieQi{
		StandardTime: t.Standard.In(loc).Format(time.RFC3339Nano),
		StartDate:    tianwen.StandardDate(t.Standard, loc).String(),
		JieqiStart:   t.Start.String(),
		JieqiEnd:     t.End.String(),
		BoundaryDay:  t.BoundaryDay,
	}
	return result, nil
}

func computeLiuRiFromStandard(core Core, standard time.Time, loc *time.Location, longitude float64) (*LiuRi, error) {
	t, err := resolveLiuRiTime(standard, loc, longitude)
	if err != nil {
		return nil, fmt.Errorf("computeLiuRi: resolve: %w", err)
	}
	nianTime, err := resolveLiuNianTimeForDate(t.Date)
	if err != nil {
		return nil, fmt.Errorf("computeLiuRi: liunian time: %w", err)
	}
	dayForRefs := tianwen.RiZhu(t.Date.Time())
	refs, err := resolveFlowRefs(core, nianTime, ganzhi.Zhu{Gan: dayForRefs.Gan, Zhi: dayForRefs.Zhi})
	if err != nil {
		return nil, err
	}
	result, err := computeLiuRi(core.ToBazi(), t, refs.dayun, refs.liunian)
	if err != nil {
		return nil, err
	}
	loc2 := t.Location
	if loc2 == nil {
		loc2 = time.UTC
	}
	result.RiJie = LiuRiJie{
		StandardTime: t.Standard.In(loc2).Format(time.RFC3339Nano),
		StandardDate: t.StandardDate.String(),
	}
	return result, nil
}

func computeLiuShiFromStandard(core Core, standard time.Time, loc *time.Location, longitude float64) (*LiuShi, error) {
	t, err := resolveLiuShiTime(standard, loc, longitude)
	if err != nil {
		return nil, fmt.Errorf("computeLiuShi: resolve: %w", err)
	}
	refs, err := liuShiRefs(core, t)
	if err != nil {
		return nil, fmt.Errorf("computeLiuShi: refs: %w", err)
	}
	result := computeLiuShi(core.ToBazi(), t, refs)
	result.ShiChen = LiuShiChen{
		StandardTime: t.Standard.In(loc).Format(time.RFC3339Nano),
		StandardDate: t.StandardDate.String(),
		Shichen:      t.Shichen,
	}
	return result, nil
}

func liuRiDayunLiunian(core Core, nianTime LiuNianTime) (*ganzhi.Zhu, *ganzhi.Zhu, error) {
	ds := dayunStepForYear(core.DaYun, core.BirthYear, nianTime.LichunYear)
	var dzZhu *ganzhi.Zhu
	if ds != nil {
		dzZhu = &ganzhi.Zhu{Gan: ds.Gan, Zhi: ds.Zhi}
	}
	ln, err := computeLiuNianFromTime(core, nianTime)
	if err != nil {
		return nil, nil, fmt.Errorf("computeLiuRi: liunian: %w", err)
	}
	var lnZhu *ganzhi.Zhu
	if ln != nil {
		lnZhu = &ganzhi.Zhu{Gan: ln.NianGan, Zhi: ln.NianZhi}
	}
	return dzZhu, lnZhu, nil
}

// computeLiuRi computes the day pillar and its interactions with the bazi chart.

// computeLiuShi computes the hour pillar and its interactions with the bazi chart.

// dayunStepForYear returns the DaYun step governing the given year, based on
// 虚岁 = year - birthYear + 1 matching the step's qi_sui/zhi_sui (虚岁) interval.
// Returns nil when: dy is nil / empty, birthYear unknown (0), year earlier than
// birth year, not yet in 大运, or past
// all steps.
func dayunStepForYear(dy *DaYun, birthYear, year int) *DaYunStep {
	if dy == nil || len(dy.Steps) == 0 || birthYear <= 0 || year < birthYear {
		return nil
	}
	for i := range dy.Steps {
		if year >= dy.Steps[i].StartYear && year <= dy.Steps[i].EndYear {
			return &dy.Steps[i]
		}
	}
	return nil
}

// computeXiaoYun computes the minor fortune (小运) by multiple schools.

func liuShiRefs(core Core, t LiuShiTime) (flowRefs, error) {
	dayDate := t.LastDate
	if t.LateZi {
		dayDate = dayDate.AddDays(1)
	}
	dayPillar := tianwen.RiZhu(dayDate.Time())
	// 大运/流年按真太阳日所属立春年（与流日同权威）。
	nianForRefs, err := resolveLiuNianTimeForDate(dayDate)
	if err != nil {
		return flowRefs{}, err
	}
	return resolveFlowRefs(core, nianForRefs, ganzhi.Zhu{Gan: dayPillar.Gan, Zhi: dayPillar.Zhi})
}
