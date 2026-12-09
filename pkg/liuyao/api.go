// Package liuyao provides 六爻 (纳甲筮法) computation.
//
// Types
//
//	Chart, Line, YaoType,
//	LiuQin, LiuShou, YongShen,
//	YongShenResult, FuShen,
//	ganzhi.WangShuai, DayRelation, TimingCandidate
//
// Constants
//
//	YaoType: LaoYin, ShaoYang, ShaoYin, LaoYang
//	LiuQin: QinFumu, QinXiongDi, QinGuanGui, QinQiCai, QinZiSun
//	LiuShou: ShouQingLong, ShouZhuQue, ShouGouChen, ShouTengShe, ShouBaiHu, ShouXuanWu
//	YongShen: YongFumu, YongXiongDi, YongGuanGui, YongQiCai, YongZiSun, YongShiYao
//	ganzhi: WSWang, WSXiang, WSXiu, WSQiu, WSSi
//
// Functions
//
//	SecureQigua() → Casting          安全随机起卦收据
//	computeChartFromTimes(st, yongShen, yaos) → Chart  装卦 + 用神 + 旺衰 + 应期
package liuyao

import (
	"time"

	"github.com/ml8s/mingligo/pkg/tianwen"
)

func yaosToInts(y [6]YaoType) [6]int {
	var out [6]int
	for i, v := range y {
		out[i] = int(v)
	}
	return out
}

// computeChartFromTimes builds a full 六爻 chart from projected times (年/月柱),
// true-solar time (日/时柱), question type, and yaos.

func computeChartFromTimes(gt time.Time, st time.Time, yongShen YongShen, yaos [6]int) Chart {
	return computeChart(tianwen.ComputeBazi(gt, st), yongShen, yaos)
}

// ComputeChart is the standard-time entry for new callers.

// ComputeChart is the standard-time entry for new callers.
func ComputeChart(
	standard time.Time,
	longitude float64,
	yongShen YongShen,
	yaos [6]int,
) (Chart, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return Chart{}, err
	}
	if err := tianwen.CheckLongitude(longitude); err != nil {
		return Chart{}, err
	}
	if err := Load(); err != nil {
		return Chart{}, err
	}
	solar := tianwen.ApparentSolarFromStandard(standard, longitude)
	chart := computeChartFromTimes(standard, solar, yongShen, yaos)
	return chart, nil
}
