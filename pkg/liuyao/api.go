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
//	YongShen: YongFumu, YongXiongDi, YongGuanGui, YongQiCai, YongZiSun, YongShiYao, YongYingYao
//	ganzhi: WSWang, WSXiang, WSXiu, WSQiu, WSSi
//
// Functions
//
//	SecureQigua() → Casting          安全随机起卦收据
//	computeChartFromTimes(st, yongShen, yaos) → Chart  装卦 + 用神 + 旺衰 + 应期
package liuyao

import (
	"errors"
	"fmt"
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
// true-solar time (日/时柱), question type, and already-validated yaos.
func computeChartFromTimes(gt time.Time, st time.Time, yongShen YongShen, yaos [6]int) (Chart, error) {
	return computeChart(tianwen.ComputeBazi(gt, st), yongShen, yaos)
}

// ComputeChart is the standard-time entry for new callers. It owns input
// validation so malformed yaos or yong-shen symbols cannot produce an empty
// board or reach symbol-table indexing.
func ComputeChart(
	standard time.Time,
	longitude float64,
	yongShen YongShen,
	yaos [6]int,
) (Chart, error) {
	if err := validateChartInput(yongShen, yaos); err != nil {
		return Chart{}, err
	}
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
	chart, err := computeChartFromTimes(standard, solar, yongShen, yaos)
	if err != nil {
		return Chart{}, err
	}
	return chart, nil
}

// ErrInvalidChart marks direct chart input outside the six-yao domain space.
var ErrInvalidChart = errors.New("invalid liuyao chart input")

func invalidChartf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidChart, fmt.Sprintf(format, args...))
}

func validateChartInput(yongShen YongShen, yaos [6]int) error {
	if yongShen < YongFumu || yongShen > YongYingYao {
		return invalidChartf("yongshen %d outside [0,%d]", int(yongShen), int(YongYingYao))
	}
	for i, value := range yaos {
		if value < int(LaoYin) || value > int(LaoYang) {
			return invalidChartf("yao %d value %d outside [%d,%d]", i+1, value, int(LaoYin), int(LaoYang))
		}
	}
	return nil
}
