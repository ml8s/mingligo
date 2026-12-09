package bazi

import "github.com/ml8s/mingligo/pkg/ganzhi"

// computeFuYi computes the fuYi (扶抑) yongshen analysis from pillars.
// Uses data-driven lookup tables for strength, congGe, and yong/xi/ji.

func fuYi(
	bz ganzhi.Bazi,
	counts WuxingCounts,
	seasonStrength SeasonStrength,
	strength DayMasterStrength,
	relations []NatalRelationFact,
) FuYiResult {
	riYuan := bz.Ri.Gan
	basis := buildFuYiBasis(bz, strength.RootType, strength.YinBiCount, relations)

	// Try congGe rules first (qualitative rule chain, not percentages).

	pat, congYong, congXi, congJi, congRule := lookupCongGeWithRule(bz)
	if pat != congGeUnknown {
		return FuYiResult{
			WuxingCount: counts.StringCount(),
			WangShuai:   seasonStrength,
			Yong:        congYong,
			Xi:          congXi,
			Ji:          congJi,
			Strength:    decodeStrengthLevel(strength.Label),
			Pattern:     string(pat),
			ModelID:     "mingligo_congge_product_model",
			Basis:       basis,
			RuleBasis:   congRule.Provenance,
		}
	}

	// Normal扶抑 (qualitative, no element count comparison).

	yong, xi, ji, ruleBasis := computeNormalYongJi(riYuan, strength.Label)

	return FuYiResult{
		WuxingCount: counts.StringCount(),
		WangShuai:   seasonStrength,
		Yong:        yong,
		Xi:          xi,
		Ji:          ji,
		Strength:    decodeStrengthLevel(strength.Label),
		ModelID:     "mingligo_fuyi_product_model",
		Basis:       basis,
		RuleBasis:   ruleBasis,
	}
}

// computeNormalYongJi determines yong/xi/ji by strength (qualitative, no scoring).

func computeNormalYongJi(riYuan ganzhi.Gan, strength StrengthLevel) (CandidateWuxing, CandidateWuxing, CandidateWuxing, RuleProvenance) {
	dmElem := ganzhi.GanWuxing(riYuan)
	rule, ok := yongJiRules[strength]
	if !ok {
		return candidateNone, candidateNone, candidateNone, RuleProvenance{
			Kind:         "product_projection",
			Source:       "MingliGo 产品事件简表",
			Quote:        "扶抑规则未命中兜底判定",
			ReviewStatus: "disclosed",
		}
	}
	// 五行关系 → 具体五行：克我者官杀、生我者印、同我者比劫、生克我者财生官杀。

	resolve := func(rel RelationKind) ganzhi.Wuxing {
		switch rel {
		case relationKeWo:
			return elementThatControls(dmElem)
		case relationShengWo:
			return elementThatGenerates(dmElem)
		case relationTongWo:
			return dmElem
		case relationShengKeWo:
			return elementThatGenerates(elementThatControls(dmElem))
		}
		return 0
	}
	return candidateFromWuxing(resolve(rule.Yong)),
		candidateFromWuxing(resolve(rule.Xi)),
		candidateFromWuxing(resolve(rule.Ji)),
		rule.RuleBasis
}
