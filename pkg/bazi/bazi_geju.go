package bazi

import "github.com/ml8s/mingligo/pkg/ganzhi"

// computeGeJu determines the month-command pattern candidate. It does not
// derive yong/xi/ji: pattern success, rescue, and final favorable elements
// require whole-chart review.
// Pattern is determined by 月令支藏干透干法 (子平正法):
//   - 建禄/月刃 → 逆用 (prioritized)
//   - 本气透干 → 用该干十神定格局
//   - 中气透干 → 用该干十神定格局
//   - 余气透干 → 用该干十神定格局
//   - 都不透 → 月令本气虚格

// GeJu computes the 格局 (month-order structure) evidence for a natal chart.
func GeJu(
	bz ganzhi.Bazi,
	analysis PillarAnalysis,
	relations []NatalRelationFact,
) GeJuResult {
	shiShens := analysis.TenGods
	riYuan := bz.Ri.Gan
	yueZhi := bz.Yue.Zhi

	// 建禄格/月刃格: month zhi is the day master's 临官(禄) or 帝旺(刃).

	if isLu, isRen := jianLuYueRenZhi(riYuan, yueZhi); isLu || isRen {
		return jianLuYueRen(bz, isRen, relations)
	}

	// 月令透干定格局: 本气→中气→余气, 第一个透干者定格.

	var patternGan ganzhi.Gan
	var patternShiShen ganzhi.ShiShen
	found := false
	patternSource := ""

	// 本气 → 中气 → 余气 遍历

	for _, source := range []TenGodSource{sourceMainQi, sourceMidQi, sourceMinQi} {
		for _, ss := range shiShens[1] {
			if ss.Source != source {
				continue
			}
			if ss.Gan == bz.Nian.Gan || ss.Gan == bz.Yue.Gan ||
				ss.Gan == bz.Ri.Gan || ss.Gan == bz.Shi.Gan {
				patternGan = ss.Gan
				patternShiShen = ss.ShiShen
				patternSource = string(source)
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	// 不透干 → 月令本气虚格

	if !found {
		for _, ss := range shiShens[1] {
			if ss.Source == sourceMainQi {
				patternGan = ss.Gan
				patternShiShen = ss.ShiShen
				patternSource = string(sourceMainQi) + "_not_transparent"
				break
			}
		}
	}

	patternElem := ganzhi.GanWuxing(patternGan)
	patternName := shiShenToPatternName(patternShiShen)

	var yongFa string

	// 顺逆用入表 geju_rules.json：吉格顺用（官财印食）、凶格逆用（杀伤）。

	if p, ok := geJuRules[patternShiShen]; ok {
		yongFa = p.Usage
	} else {
		yongFa = "逆用"
		patternName = geJuZa
	}

	return GeJuResult{
		Pattern:          patternName,
		Usage:            yongFa,
		Basis:            geJuEvidence,
		PatternGod:       ganzhi.GanName(patternGan),
		PatternGodTenGod: ganzhi.DecodeShiShen(patternShiShen),
		PatternGodSource: patternSource,
		ShengKe:          buildGeJuShengKe(bz, &patternGan, patternElem, relations),
	}
}

func jianLuYueRen(bz ganzhi.Bazi, isYueRen bool, relations []NatalRelationFact) GeJuResult {
	dmElem := ganzhi.GanWuxing(bz.Ri.Gan)
	patternName := geJuJianLu
	if isYueRen {
		patternName = geJuYueRen
	}
	return GeJuResult{
		Pattern:          patternName,
		Usage:            "逆用",
		Basis:            geJuEvidence,
		PatternGodSource: map[bool]string{true: "month_blade", false: "month_lu"}[isYueRen],
		ShengKe:          buildGeJuShengKe(bz, nil, dmElem, relations),
	}
}

// jianLuYueRenZhi checks if a zhi is the day master's 临官(禄) or 帝旺(刃).

func jianLuYueRenZhi(riGan ganzhi.Gan, yueZhi ganzhi.Zhi) (isLu, isYueRen bool) {
	stages, err := ganzhi.ChangShengStages(riGan)
	if err != nil {
		return false, false
	}
	if len(stages) < 5 {
		return false, false
	}
	lu := stages[3]  // 临官 = 禄
	ren := stages[4] // 帝旺 = 刃

	switch yueZhi {
	case lu:
		return true, false
	case ren:
		// 《三命通会·论阳刃》：五阳干有刃，五阴干无刃。
		// 阴干帝旺位仍可作为十二长生事实，但不得命名为月刃格。

		if int(riGan)%2 != 1 {
			return false, false
		}
		return false, true
	}
	return false, false
}

// shiShenToPatternName converts a shishen to its pattern name.
// 格局格名入表 geju_rules.json（《子平真诠》官杀财印食伤各成一格）。

func shiShenToPatternName(ss ganzhi.ShiShen) GeJuKind {
	if p, ok := geJuRules[ss]; ok {
		return p.Name
	}
	return geJuZa
}
