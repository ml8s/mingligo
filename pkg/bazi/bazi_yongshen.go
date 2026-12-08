package bazi

import (
	"encoding/json"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// Candidate closures replace nullable domain facts with explicit states.

// NoSecondaryWuxing and NoSelfHeName are the 无候选 display texts of the
// 调候 and 自合 tables.
const (
	NoSecondaryWuxing = "无辅调候"
	NoSelfHeName      = "无自合"
)

// FuYiResult is the fuYi (扶抑) yongshen analysis based on day-master strength.
// Pattern is non-empty when a special pattern is detected (e.g. 从旺格、从杀格).
type FuYiResult struct {
	WuxingCount map[string]int    `json:"wuxing_count"`
	WangShuai   map[string]string `json:"wang_shuai"`
	Yong        CandidateWuxing   `json:"yong"`
	Xi          CandidateWuxing   `json:"xi"`
	Ji          CandidateWuxing   `json:"ji"`
	Strength    string            `json:"qiang_ruo"`
	Pattern     string            `json:"ge_ju,omitempty"`
	ModelID     string            `json:"fu_yi_model_id"`
	Basis       FuYiBasis         `json:"basis"`
	RuleBasis   RuleProvenance    `json:"rule_basis"`
}

// TiaoHouResult is the TiaoHou (调候) yongshen analysis based on climate.
type TiaoHouResult struct {
	PrimaryWuxing       string                  `json:"primary_wuxing"`
	SecondaryWuxing     string                  `json:"secondary_wuxing"`
	Season              string                  `json:"season"`
	ModelID             string                  `json:"tiao_hou_model_id"`
	Primary             TiaoHouAvailability     `json:"primary"`
	Secondary           *TiaoHouAvailability    `json:"secondary,omitempty"`
	SecondaryCondition  string                  `json:"secondary_condition,omitempty"`
	Evidence            TiaoHouEvidence         `json:"basis"`
	Conditions          []TiaoHouConditionMatch `json:"conditions"`
	SelectedConditionID string                  `json:"selected_condition_id,omitempty"`
}

// MarshalJSON emits an explicit, all-null secondary object when there is no
// 辅调候 candidate. An absent secondary is itself a meaningful 调候 fact
// (checked and found none), so the output keeps the field present with null
// facts instead of omitting it.
func (r TiaoHouResult) MarshalJSON() ([]byte, error) {
	type plain TiaoHouResult
	if r.Secondary != nil {
		return json.Marshal(plain(r))
	}
	return json.Marshal(struct {
		plain
		Secondary json.RawMessage `json:"secondary"`
	}{
		plain:     plain(r),
		Secondary: json.RawMessage(`{"guan_xi_links":null,"hidden":null,"occurrences":null,"gan":null,"transparent":null}`),
	})
}

// GeJuResult is the GeJu (格局) structural candidate based on the month
// command. It deliberately does not emit yong/xi/ji: pattern success,
// rescue, and final favorable elements require whole-chart review.
type GeJuResult struct {
	Pattern GeJuKind `json:"ge_ju"`
	// GeShenTou is the pattern-god transparency conclusion.

	GeShenTou bool            `json:"ge_shen_tou"`
	Usage     string          `json:"usage"` // "顺用" or "逆用"
	Basis     ClassicEvidence `json:"basis"`
	// 结构事实：月令格神与来源。当前模型未完整实现相神、成格、败格、
	// 救应，因此 Pattern 是格局候选，不是子平真诠完整成格结论。

	PatternGod       string        `json:"ge_ju_shen,omitempty"`
	PatternGodTenGod string        `json:"ge_ju_shen_shi_shen,omitempty"`
	PatternGodSource string        `json:"ge_ju_shen_source"`
	Structure        GeJuStructure `json:"structure"`
}

// GuanSha is the officer/killing mixture conclusion.
type GuanSha struct {
	QuQing bool `json:"qu_qing"`
}

// CaiKu is the wealth-tomb conclusion.
type CaiKu struct {
	Xian     bool `json:"xian"`
	XingRuKu bool `json:"xing_ru_ku"`
}

// ComputeYongshenEvidence computes the fuYi/TiaoHou candidates and the GeJu
// structural evidence. GeJu is not a Yongshen candidate.

func computeYongShenEvidenceFromAnalysis(
	core Core, analysis PillarAnalysis, relations []NatalRelationFact,
) (FuYiResult, TiaoHouResult, GeJuResult) {
	bz := core.ToBazi()
	counts := computeWuxingCounts(bz, analysis.HiddenStems)
	seasonStrength := seasonStrengthOf(bz.Yue.Zhi)
	strength := analyzeDayMasterStrength(bz, analysis.HiddenStems)

	return fuYi(bz, counts, seasonStrength, strength, relations),
		computeTiaoHou(bz, core.YueLingSegment, relations),
		GeJu(bz, analysis, relations)
}

// computeWangShuaiMap returns the 旺相休囚死 for all five elements.

// SeasonStrength is the per-element strength labels under the current season.
type SeasonStrength map[string]string

func seasonStrengthOf(yueZhi ganzhi.Zhi) SeasonStrength {
	return map[string]string{
		ganzhi.DecodeWuxing(ganzhi.WxMu):   ganzhi.DecodeWangShuai(ganzhi.WangShuaiOf(ganzhi.WxMu, yueZhi)),
		ganzhi.DecodeWuxing(ganzhi.WxHuo):  ganzhi.DecodeWangShuai(ganzhi.WangShuaiOf(ganzhi.WxHuo, yueZhi)),
		ganzhi.DecodeWuxing(ganzhi.WxTu):   ganzhi.DecodeWangShuai(ganzhi.WangShuaiOf(ganzhi.WxTu, yueZhi)),
		ganzhi.DecodeWuxing(ganzhi.WxJin):  ganzhi.DecodeWangShuai(ganzhi.WangShuaiOf(ganzhi.WxJin, yueZhi)),
		ganzhi.DecodeWuxing(ganzhi.WxShui): ganzhi.DecodeWangShuai(ganzhi.WangShuaiOf(ganzhi.WxShui, yueZhi)),
	}
}
