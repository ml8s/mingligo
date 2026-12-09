package bazi

import (
	"slices"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// ShenShaProjection describes a single shensha hit on a pillar.
// Evidence-backed rules additionally carry a stable rule ID and citation.
// Legacy projections remain optional until their tables are audited in the
// ongoing shensha provenance batches.
type ShenShaProjection struct {
	Name        ShenShaName      `json:"name"`
	Category    ShenShaCategory  `json:"category"`
	Description string           `json:"description"`
	RuleID      *string          `json:"rule_id,omitempty"`
	Basis       *ClassicEvidence `json:"basis,omitempty"`
}

type ganZhiPair struct {
	gan ganzhi.Gan
	zhi ganzhi.Zhi
}

// ShenShaFlowScope distinguishes flow-rule namespaces so the same classical
// lookup is not reused as one natal rule across annual and monthly flows.
type ShenShaFlowScope string

const (
	// ShenShaFlowAnnual marks a rule hit by the flow-year branch/stem.
	ShenShaFlowAnnual ShenShaFlowScope = "annual"
	// ShenShaFlowMonth marks a rule hit by the flow-month branch/stem.
	ShenShaFlowMonth ShenShaFlowScope = "month"
	// ShenShaFlowDaily marks a rule hit by the flow-day branch/stem.
	ShenShaFlowDaily ShenShaFlowScope = "daily"
)

func flowShenShaRuleID(scope ShenShaFlowScope, suffix string) string {
	return "bazi.shensha.flow." + string(scope) + "." + suffix
}

// ruleIDPtr returns a stable rule identity only when callers supply one.
func ruleIDPtr(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

// shenshaEvidencePtr keeps unevidenced legacy shensha out of the citation
// contract until their dedicated audit batches are complete.
func shenshaEvidencePtr(ruleID string) *ClassicEvidence {
	evidence, ok := shenshaProvenance[ruleID]
	if !ok {
		return nil
	}
	return &evidence
}

// Package-level lookup maps, populated by Load() from data/shensha.json.

var (
	taohuaZhiMap   map[ganzhi.Zhi]ganzhi.Zhi
	yimaZhiMap     map[ganzhi.Zhi]ganzhi.Zhi
	huagaiZhiMap   map[ganzhi.Zhi]ganzhi.Zhi
	yangRenLookup  map[ganzhi.Gan]ganzhi.Zhi
	jieshaZhi      map[ganzhi.Zhi]ganzhi.Zhi
	zaishaZhi      map[ganzhi.Zhi]ganzhi.Zhi
	hongluanLookup map[ganzhi.Zhi]ganzhi.Zhi
	tianxiLookup   map[ganzhi.Zhi]ganzhi.Zhi
)

var tianYiLookup map[ganzhi.Gan][]ganzhi.Zhi

var (
	tiandeTargets   map[ganzhi.Zhi][]tianDeTarget
	yuedeGan        map[ganzhi.Zhi]ganzhi.Gan
	jiangxingLookup map[ganzhi.Zhi]ganzhi.Zhi
	jinyuLookup     map[ganzhi.Gan][]ganzhi.Zhi
	taiJiLookup     map[ganzhi.Gan][]ganzhi.Zhi
	tianChuLookup   map[ganzhi.Gan][]ganzhi.Zhi
	fuXingLookup    map[ganzhi.Gan][]ganzhi.Zhi
	guoYinLookup    map[ganzhi.Gan][]ganzhi.Zhi
	yueEnGan        map[ganzhi.Zhi][]ganzhi.Gan
	xueRenLookup    map[ganzhi.Gan]ganzhi.Zhi
	feiRenLookup    map[ganzhi.Gan]ganzhi.Zhi
	wangShenZhi     map[ganzhi.Zhi]ganzhi.Zhi
	deXiuByMonth    map[ganzhi.Zhi]deXiuStems
	yinChaYangCuo   map[int]struct{}
	tongZiSeason    map[int][]ganzhi.Zhi
	tongZiNayin     map[ganzhi.Wuxing][]ganzhi.Zhi
	tianLuoDiWang   map[ganzhi.Zhi]ShenShaName
	shiEDaBai       map[int]struct{}
)

type deXiuStems struct {
	De  []ganzhi.Gan
	Xiu []ganzhi.Gan
}

// tianDeTarget 天德贵人的匹配目标：天德可为天干型（如正月见丁）或地支型（如二月见申）。

type tianDeTarget struct {
	IsZhi bool
	Gan   ganzhi.Gan
	Zhi   ganzhi.Zhi
}

// mergeShenSha purely appends per-pillar shensha hits. Deduplication stays
// inside each producer (its own marked/seen set); no cross-producer dedup exists.

func mergeShenSha(dst, hits [4][]ShenShaProjection) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	for i := range out {
		out[i] = append(append([]ShenShaProjection{}, dst[i]...), hits[i]...)
	}
	return out
}

// ShenShaProjections computes all shensha for the bazi chart, grouped by pillar.

func shenShaProjections(bz ganzhi.Bazi, gender ganzhi.Gender) [4][]ShenShaProjection {
	riYuan := bz.Ri.Gan
	yueZhi := bz.Yue.Zhi
	zhus := bz.Slice()
	var out [4][]ShenShaProjection
	zhi := [4]ganzhi.Zhi{zhus[0].Zhi, zhus[1].Zhi, zhus[2].Zhi, zhus[3].Zhi}
	seasonIdx := sanHuiSeasonIndex(yueZhi)
	nianZhi := zhus[0].Zhi
	// yearSanHuiIdx（年支三会组）供孤辰寡宿使用：寅卯辰→0 巳午未→1 申酉戌→2 亥子丑→3。
	// 孤辰寡宿以年支为准（亥子丑人见寅为孤、见戌为寡），与月支三会组不同。

	yearSanHuiIdx := ((int(nianZhi) - 3 + 12) % 12) / 3

	out = mergeShenSha(out, addTianYi(bz, riYuan, zhus[0].Gan))
	out = mergeShenSha(out, addTaiJi(bz, riYuan, zhus[0].Gan))
	out = mergeShenSha(out, addDeXiu(bz, yueZhi))
	out = mergeShenSha(out, addTianChu(bz, riYuan, zhus[0].Gan))
	out = mergeShenSha(out, addFuXing(bz, riYuan))
	out = mergeShenSha(out, addGuoYin(bz, riYuan))
	out = mergeShenSha(out, addWenChang(bz, riYuan))
	out = mergeShenSha(out, addXueTang(bz))
	out = mergeShenSha(out, addLuShen(bz, riYuan))
	out = mergeShenSha(out, addYangRen(bz, riYuan))
	out = mergeShenSha(out, addFeiRen(bz, riYuan))
	out = mergeShenSha(out, addWangShen(bz, nianZhi))
	out = mergeShenSha(out, addYinChaYangCuo(bz))
	out = mergeShenSha(out, addTongZi(bz, seasonIdx))
	out = mergeShenSha(out, addTianDeHe(bz, yueZhi))
	out = mergeShenSha(out, addTianDe(bz, yueZhi))
	out = mergeShenSha(out, addYueDe(bz, yueZhi))
	out = mergeShenSha(out, addYueDeHe(bz, yueZhi))
	out = mergeShenSha(out, addTaoHua(bz, zhi))
	out = mergeShenSha(out, addYiMa(bz, zhi))
	out = mergeShenSha(out, addHuaGai(bz, zhi))
	out = mergeShenSha(out, addJiangXing(bz, zhi))
	out = mergeShenSha(out, addJieSha(bz, zhi))
	out = mergeShenSha(out, addZaiSha(bz, zhi))
	out = mergeShenSha(out, addGuChenGuaSu(bz, yearSanHuiIdx))
	out = mergeShenSha(out, addHongLuanTianXi(bz, nianZhi))
	out = mergeShenSha(out, addJinYu(bz, riYuan))
	out = mergeShenSha(out, addCiGuan(bz))
	out = mergeShenSha(out, addYueEn(bz, yueZhi))
	out = mergeShenSha(out, addTianShe(bz, yueZhi))
	out = mergeShenSha(out, addTianLuoDiWang(bz))
	out = mergeShenSha(out, addGouJiao(bz, nianZhi, zhus[0].Gan, gender))
	out = mergeShenSha(out, addYuanChen(bz, nianZhi, zhus[0].Gan, gender))
	out = mergeShenSha(out, addXueRen(bz, riYuan))
	out = mergeShenSha(out, addSiFei(bz, seasonIdx))
	out = mergeShenSha(out, addShiEDaBai(bz))

	return out
}

// addTianYi 天乙贵人：按日干与年干双查（兼容两种流派），同一柱只标注一次（去重）。

func addTianYi(bz ganzhi.Bazi, riYuan, nianGan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	marked := map[int]bool{}
	mark := func(gan ganzhi.Gan) {
		targets, ok := tianYiLookup[gan]
		if !ok {
			return
		}
		for pi, p := range bz.Slice() {
			if marked[pi] || !slices.Contains(targets, p.Zhi) {
				continue
			}
			marked[pi] = true
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "天乙贵人",
				Category:    ShenShaCategoryJi,
				Description: "天乙贵位命中；救应取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.stem.tian_yi"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.tian_yi"),
			})
		}
	}
	mark(riYuan)
	mark(nianGan)
	return out
}

var wenChangLookup map[ganzhi.Gan][]ganzhi.Zhi

func addTaiJi(bz ganzhi.Bazi, riYuan, nianGan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	marked := map[int]bool{}
	mark := func(gan ganzhi.Gan) {
		for pi, p := range bz.Slice() {
			if marked[pi] || !slices.Contains(taiJiLookup[gan], p.Zhi) {
				continue
			}
			marked[pi] = true
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "太极贵人",
				Category:    ShenShaCategoryJi,
				Description: "太极贵位命中；才智贵气取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.stem.tai_ji"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.tai_ji"),
			})
		}
	}
	mark(riYuan)
	mark(nianGan)
	return out
}

// addDeXiu 按月令三合组匹配德/秀天干；这是古籍表格的存在性投影。
// 原文的吉断还要求“无破冲克压”，引擎当前不推断冲克压后的减力结果，
// 因此输出只携带命理事实与出处，不把该条件包装成已完成判断。
func addDeXiu(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	group, ok := deXiuByMonth[yueZhi]
	if !ok {
		return out
	}
	for pi, p := range bz.Slice() {
		if slices.Contains(group.De, p.Gan) || slices.Contains(group.Xiu, p.Gan) {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "德秀贵人",
				Category:    ShenShaCategoryJi,
				Description: "原文以无破冲克压为吉断条件；此处仅记录德秀存在",
				RuleID:      ruleIDPtr("bazi.shensha.natal.month.de_xiu"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.month.de_xiu"),
			})
		}
	}
	return out
}

func addTianChu(bz ganzhi.Bazi, riYuan, nianGan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, appendTianChu(bz, riYuan))
	out = mergeShenSha(out, appendTianChu(bz, nianGan))
	return out
}

// appendTianChu 按《三车一览·论天厨禄贵》取“食神与禄全见”：
// 参照干先见食神天干，再于任一柱见其食神禄位支，方在禄位支落神煞。
func appendTianChu(bz ganzhi.Bazi, refGan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	targets, ok := tianChuLookup[refGan]
	if !ok {
		return out
	}
	zhus := bz.Slice()
	hasFoodGod := false
	for _, p := range zhus {
		if ganzhi.ShiShenFromGan(refGan, p.Gan) == ganzhi.ShiShenShiShen {
			hasFoodGod = true
			break
		}
	}
	if !hasFoodGod {
		return out
	}
	for pi, p := range zhus {
		if slices.Contains(targets, p.Zhi) {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "天厨贵人",
				Category:    ShenShaCategoryJi,
				Description: "食神就禄位命中；食禄取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.stem.tian_chu"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.tian_chu"),
			})
		}
	}
	return out
}

func addFuXing(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, appendShenShaByGanLookup(bz, riYuan, fuXingLookup, shenShaFuXing, ShenShaCategoryJi, "现代福星逐干表存在性命中；福断语不作为已完成判断", "bazi.shensha.natal.stem.fu_xing"))
	return out
}

func addGuoYin(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, appendShenShaByGanLookup(bz, riYuan, guoYinLookup, shenShaGuoYin, ShenShaCategoryJi, "现行国印逐干表存在性命中；掌印取象不作为已完成判断", "bazi.shensha.natal.stem.guo_yin"))
	return out
}

func addWenChang(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, appendShenShaByGanLookup(bz, riYuan, wenChangLookup, shenShaWenChang, ShenShaCategoryJi, "《命理探源》按日主解释的文昌命中；学业断语不作为已完成判断", "bazi.shensha.natal.stem.wen_chang"))
	return out
}

// addXueTang 采用《三命通会》学堂正位：年命纳音五行的长生支上，
// 再见同一纳音五行的干支，方为学堂。

func addXueTang(bz ganzhi.Bazi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addNayinStageShenSha(bz, "学堂", "年命纳音长生位命中；学业取象不作已完成判断", true, "bazi.shensha.natal.nayin.xuetang"))
	return out
}

func addLuShen(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, appendLuShen(bz, riYuan))
	return out
}

// appendLuShen maps the cited ten-stem lu table to the 临官 stage of the
// existing ChangSheng table; the resulting branch table is exactly 甲寅、乙卯、
// 丙戊巳、丁己午、庚申、辛酉、壬亥、癸子.
func appendLuShen(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	stageRow, err := ganzhi.ChangShengStages(riYuan)
	if err != nil {
		return out
	}
	if len(stageRow) != 12 {
		return out
	}
	for pi, p := range zhus {
		if stageRow[3] == p.Zhi {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        shenShaLuShen,
				Category:    ShenShaCategoryJi,
				Description: "日干临官禄位命中；福禄取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.stem.lu_shen"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.lu_shen"),
			})
		}
	}
	return out
}

// addCiGuan 采用《三命通会》词馆正位：年命纳音五行的临官支上，
// 再见同一纳音五行的干支，方为词馆。

func addCiGuan(bz ganzhi.Bazi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addNayinStageShenSha(bz, "词馆", "年命纳音同气临官位；文才断语不作为已完成判断", false, "bazi.shensha.natal.nayin.ci_guan"))
	return out
}

func addNayinStageShenSha(bz ganzhi.Bazi, name ShenShaName, desc string, changSheng bool, ruleID string) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	yearElement := ganzhi.NayinWuxingOf(zhus[0].Gan, zhus[0].Zhi)
	if yearElement == 0 {
		return out
	}
	targets := nayinStageBranches(changSheng)
	for pi, p := range zhus {
		if ganzhi.NayinWuxingOf(p.Gan, p.Zhi) != yearElement {
			continue
		}
		if p.Zhi == targets[yearElement] {
			out[pi] = append(out[pi], ShenShaProjection{
				Name: name, Category: ShenShaCategoryJi, Description: desc,
				RuleID: ruleIDPtr(ruleID), Basis: shenshaEvidencePtr(ruleID),
			})
		}
	}
	return out
}

func nayinStageBranches(changSheng bool) map[ganzhi.Wuxing]ganzhi.Zhi {
	if changSheng {
		return map[ganzhi.Wuxing]ganzhi.Zhi{
			ganzhi.WxMu:   ganzhi.ZhiHai,
			ganzhi.WxHuo:  ganzhi.ZhiYin,
			ganzhi.WxTu:   ganzhi.ZhiShen,
			ganzhi.WxJin:  ganzhi.ZhiSi,
			ganzhi.WxShui: ganzhi.ZhiShen,
		}
	}
	return map[ganzhi.Wuxing]ganzhi.Zhi{
		ganzhi.WxMu:   ganzhi.ZhiYin,
		ganzhi.WxHuo:  ganzhi.ZhiSi,
		ganzhi.WxTu:   ganzhi.ZhiHai,
		ganzhi.WxJin:  ganzhi.ZhiShen,
		ganzhi.WxShui: ganzhi.ZhiHai,
	}
}

func addYangRen(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	for pi, p := range zhus {
		if yangRenLookup[riYuan] == p.Zhi {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "羊刃",
				Category:    ShenShaCategoryXiong,
				Description: "日干刃位命中；刚断冲动取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.stem.yang_ren"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.yang_ren"),
			})
		}
	}
	return out
}

func addFeiRen(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	feiRenRuleID := ""
	if ganzhi.GanYinYang(riYuan) == ganzhi.Yang {
		feiRenRuleID = "bazi.shensha.natal.stem.fei_ren.yang"
	} else {
		feiRenRuleID = "bazi.shensha.natal.stem.fei_ren.yin"
	}
	for pi, p := range zhus {
		if feiRenLookup[riYuan] == p.Zhi {
			out[pi] = append(out[pi], ShenShaProjection{
				Name: "飞刃", Category: ShenShaCategoryXiong, Description: "羊刃冲位命中；动荡取象不作已完成判断",
				RuleID: ruleIDPtr(feiRenRuleID), Basis: shenshaEvidencePtr(feiRenRuleID),
			})
		}
	}
	return out
}

func addWangShen(bz ganzhi.Bazi, nianZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	target, ok := wangShenZhi[nianZhi]
	if !ok {
		return out
	}
	for pi, p := range bz.Slice() {
		if p.Zhi == target {
			out[pi] = append(out[pi], ShenShaProjection{
				Name: "亡神", Category: ShenShaCategoryXiong, Description: "亡神位命中；暗耗取象不作已完成判断",
				RuleID: ruleIDPtr("bazi.shensha.natal.branch.wang_shen"),
				Basis:  shenshaEvidencePtr("bazi.shensha.natal.branch.wang_shen"),
			})
		}
	}
	return out
}

func addYinChaYangCuo(bz ganzhi.Bazi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	if _, ok := yinChaYangCuo[ganzhi.SixtyCycleIndex(bz.Ri.Gan, bz.Ri.Zhi)]; ok {
		out[2] = append(out[2], ShenShaProjection{
			Name:        "阴差阳错",
			Category:    ShenShaCategoryXiong,
			Description: "日柱命中阴阳差错十二日；原文男女断语带性别条件，当前仅输出存在事实",
			RuleID:      ruleIDPtr("bazi.shensha.natal.day.yin_cha_yang_cuo"),
			Basis:       shenshaEvidencePtr("bazi.shensha.natal.day.yin_cha_yang_cuo"),
		})
	}
	return out
}

func addTongZi(bz ganzhi.Bazi, seasonIdx int) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	checkBranches := func(targets []ganzhi.Zhi) bool {
		if len(targets) == 0 {
			return false
		}
		for _, p := range zhus[2:] {
			for _, target := range targets {
				if p.Zhi == target {
					return true
				}
			}
		}
		return false
	}
	if checkBranches(tongZiSeason[seasonIdx]) {
		out[2] = append(out[2], ShenShaProjection{
			Name:        "童子煞",
			Category:    ShenShaCategoryZhongXing,
			Description: "现行童子煞工程口径存在性命中；幼病姻缘取象不作为已完成判断",
			RuleID:      ruleIDPtr("bazi.shensha.natal.day.tong_zi"),
			Basis:       shenshaEvidencePtr("bazi.shensha.natal.day.tong_zi"),
		})
		return out
	}
	yearElement := ganzhi.NayinWuxingOf(zhus[0].Gan, zhus[0].Zhi)
	if checkBranches(tongZiNayin[yearElement]) {
		out[2] = append(out[2], ShenShaProjection{
			Name:        "童子煞",
			Category:    ShenShaCategoryZhongXing,
			Description: "现行童子煞工程口径存在性命中；幼病姻缘取象不作为已完成判断",
			RuleID:      ruleIDPtr("bazi.shensha.natal.day.tong_zi"),
			Basis:       shenshaEvidencePtr("bazi.shensha.natal.day.tong_zi"),
		})
	}
	return out
}

func addTianDeHe(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	targets, ok := tiandeTargets[yueZhi]
	if !ok {
		return out
	}
	zhus := bz.Slice()
	for _, target := range targets {
		for pi, p := range zhus {
			hit := false
			if target.IsZhi {
				hit = ganzhi.IsZhiHe(target.Zhi, p.Zhi)
			} else {
				hit = ganzhi.IsGanHe(target.Gan, p.Gan)
			}
			if hit {
				out[pi] = append(out[pi], ShenShaProjection{
					Name:        shenShaTianDeHe,
					Category:    ShenShaCategoryJi,
					Description: "天德合干命中；福佑取象不作已完成判断",
					RuleID:      ruleIDPtr("bazi.shensha.natal.month.tian_de_he"),
					Basis:       shenshaEvidencePtr("bazi.shensha.natal.month.tian_de_he"),
				})
			}
		}
	}
	return out
}

func addTianDe(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	targets, ok := tiandeTargets[yueZhi]
	if !ok {
		return out
	}
	for _, tgt := range targets {
		for pi, p := range zhus {
			hit := false
			if tgt.IsZhi {
				hit = p.Zhi == tgt.Zhi
			} else {
				hit = p.Gan == tgt.Gan
			}
			if hit {
				out[pi] = append(out[pi], ShenShaProjection{
					Name:        shenShaTianDe,
					Category:    ShenShaCategoryJi,
					Description: "天德命中；福佑取象不作已完成判断",
					RuleID:      ruleIDPtr("bazi.shensha.natal.month.tian_de"),
					Basis:       shenshaEvidencePtr("bazi.shensha.natal.month.tian_de"),
				})
			}
		}
	}
	return out
}

func addYueDe(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	targetStem, ok := yuedeGan[yueZhi]
	if !ok {
		return out
	}
	for pi, p := range zhus {
		if p.Gan == targetStem {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        shenShaYueDe,
				Category:    ShenShaCategoryJi,
				Description: "月德干命中；福佑取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.month.yue_de"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.month.yue_de"),
			})
		}
	}
	return out
}

// addYueDeHe follows the disclosed classic table: each triad month resolves to
// one 月德 stem; its six-harmony partner is the 月德合 stem.
func addYueDeHe(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	targetStem, ok := yuedeGan[yueZhi]
	if !ok {
		return out
	}
	for pi, p := range bz.Slice() {
		if ganzhi.IsGanHe(targetStem, p.Gan) {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        shenShaYueDeHe,
				Category:    ShenShaCategoryJi,
				Description: "月德合干命中；福佑取象不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.month.yue_de_he"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.month.yue_de_he"),
			})
		}
	}
	return out
}

// addTriadShenSha 三合类神煞（驿马/桃花/华盖/劫煞/灾煞/将星）：
// 以年支与日支为参考（兼容两种流派），同一柱同一神煞只标注一次（去重）。

func addTriadShenSha(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi, lookup map[ganzhi.Zhi]ganzhi.Zhi, name ShenShaName, cat ShenShaCategory, desc, ruleID string) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	marked := map[int]bool{}
	for _, refIdx := range []int{0, 2} { // year & day zhi
		if tb, ok := lookup[zhi[refIdx]]; ok {
			for pi, p := range zhus {
				if p.Zhi == tb && !marked[pi] {
					marked[pi] = true
					out[pi] = append(out[pi], ShenShaProjection{
						Name: name, Category: cat, Description: desc,
						RuleID: ruleIDPtr(ruleID), Basis: shenshaEvidencePtr(ruleID),
					})
				}
			}
		}
	}
	return out
}

func addTaoHua(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addTriadShenSha(bz, zhi, taohuaZhiMap, "桃花", ShenShaCategoryZhongXing, "三合沐浴位命中；婚恋取象不作已完成判断", "bazi.shensha.natal.triad.taohua"))
	return out
}

func addYiMa(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addTriadShenSha(bz, zhi, yimaZhiMap, "驿马", ShenShaCategoryZhongXing, "三合冲位命中；迁移取象不作已完成判断", "bazi.shensha.natal.triad.yima"))
	return out
}

func addHuaGai(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addTriadShenSha(bz, zhi, huagaiZhiMap, "华盖", ShenShaCategoryZhongXing, "三合库位命中；孤高才艺取象不作已完成判断", "bazi.shensha.natal.triad.huagai"))
	return out
}

func addJiangXing(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addTriadShenSha(bz, zhi, jiangxingLookup, "将星", ShenShaCategoryJi, "三合中位命中；权威取象不作已完成判断", "bazi.shensha.natal.triad.jiangxing"))
	return out
}

func addJieSha(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addTriadShenSha(bz, zhi, jieshaZhi, "劫煞", ShenShaCategoryXiong, "三合绝位命中；破耗是非取象不作已完成判断", "bazi.shensha.natal.triad.jiesha"))
	return out
}

func addZaiSha(bz ganzhi.Bazi, zhi [4]ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	out = mergeShenSha(out, addTriadShenSha(bz, zhi, zaishaZhi, "灾煞", ShenShaCategoryXiong, "劫煞前一位命中；灾病取象不作已完成判断", "bazi.shensha.natal.triad.zaisha"))
	return out
}

func addGuChenGuaSu(bz ganzhi.Bazi, seasonIdx int) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	guchenBranches := [4]ganzhi.Zhi{6, 9, 12, 3}
	guasuBranches := [4]ganzhi.Zhi{2, 5, 8, 11}
	for pi, p := range zhus {
		if p.Zhi == guchenBranches[seasonIdx] {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "孤辰",
				Category:    ShenShaCategoryXiong,
				Description: "年支三会组进前一辰；孤断不作为已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.branch.gu_chen"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.branch.gu_chen"),
			})
		}
		if p.Zhi == guasuBranches[seasonIdx] {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "寡宿",
				Category:    ShenShaCategoryXiong,
				Description: "年支三会组退后一辰；寡断不作为已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.branch.gua_su"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.branch.gua_su"),
			})
		}
	}
	return out
}

func addHongLuanTianXi(bz ganzhi.Bazi, nianZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	if target, ok := hongluanLookup[nianZhi]; ok {
		for pi, p := range zhus {
			if p.Zhi == target {
				out[pi] = append(out[pi], ShenShaProjection{
					Name: "红鸾", Category: ShenShaCategoryJi, Description: "驾后红鸾位命中；婚恋取象不作已完成判断",
					RuleID: ruleIDPtr("bazi.shensha.natal.branch.hong_luan"),
					Basis:  shenshaEvidencePtr("bazi.shensha.natal.branch.hong_luan"),
				})
			}
		}
	}
	if target, ok := tianxiLookup[nianZhi]; ok {
		for pi, p := range zhus {
			if p.Zhi == target {
				out[pi] = append(out[pi], ShenShaProjection{
					Name: "天喜", Category: ShenShaCategoryJi, Description: "驾后天喜位命中；喜庆取象不作已完成判断",
					RuleID: ruleIDPtr("bazi.shensha.natal.branch.tian_xi"),
					Basis:  shenshaEvidencePtr("bazi.shensha.natal.branch.tian_xi"),
				})
			}
		}
	}
	return out
}

func addJinYu(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	targets, ok := jinyuLookup[riYuan]
	if !ok {
		return out
	}
	for pi, p := range bz.Slice() {
		if !slices.Contains(targets, p.Zhi) {
			continue
		}
		out[pi] = append(out[pi], ShenShaProjection{
			Name:        "金舆",
			Category:    ShenShaCategoryJi,
			Description: "金舆位命中；财舆出行取象不作已完成判断",
			RuleID:      ruleIDPtr("bazi.shensha.natal.stem.jin_yu"),
			Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.jin_yu"),
		})
	}
	return out
}

func addYueEn(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	targets, ok := yueEnGan[yueZhi]
	if !ok {
		return out
	}
	for _, ts := range targets {
		for pi, p := range zhus {
			if p.Gan == ts {
				out[pi] = append(out[pi], ShenShaProjection{
					Name:        "月恩",
					Category:    ShenShaCategoryJi,
					Description: "月支生天干的月恩存在性命中；福佑断语不作为已完成判断",
					RuleID:      ruleIDPtr("bazi.shensha.natal.month.yue_en"),
					Basis:       shenshaEvidencePtr("bazi.shensha.natal.month.yue_en"),
				})
			}
		}
	}
	return out
}

func addTianShe(bz ganzhi.Bazi, yueZhi ganzhi.Zhi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	season := sanHuiSeasonIndex(yueZhi)
	tianSheChecks := [4]ganZhiPair{{5, 3}, {1, 7}, {5, 9}, {1, 1}} // 戊寅, 甲午, 戊申, 甲子
	if season >= 0 && season < 4 {
		pair := tianSheChecks[season]
		if zhus[2].Gan == pair.gan && zhus[2].Zhi == pair.zhi {
			out[2] = append(out[2], ShenShaProjection{
				Name:        "天赦",
				Category:    ShenShaCategoryJi,
				Description: "月令季节与日柱同见天赦；吉断带贵人条件，当前仅输出存在事实",
				RuleID:      ruleIDPtr("bazi.shensha.natal.day.tian_she"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.day.tian_she"),
			})
		}
	}
	return out
}

func addTianLuoDiWang(bz ganzhi.Bazi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	yearElement := ganzhi.NayinWuxingOf(zhus[0].Gan, zhus[0].Zhi)
	for pi, p := range zhus {
		label, ok := tianLuoDiWang[p.Zhi]
		if ok && ((label == shenShaTianLuo && yearElement == ganzhi.WxHuo) ||
			(label == shenShaDiWang && (yearElement == ganzhi.WxShui || yearElement == ganzhi.WxTu))) {
			ruleID := "bazi.shensha.natal.branch.tian_luo"
			description := "年命纳音火见戌亥；凶断不作为已完成判断"
			if label == shenShaDiWang {
				ruleID = "bazi.shensha.natal.branch.di_wang"
				description = "年命纳音水土见辰巳；凶断不作为已完成判断"
			}
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        label,
				Category:    ShenShaCategoryXiong,
				Description: description,
				RuleID:      ruleIDPtr(ruleID),
				Basis:       shenshaEvidencePtr(ruleID),
			})
		}
	}
	return out
}

// sanHuiSeasonIndex returns 寅卯辰→0、巳午未→1、申酉戌→2、亥子丑→3.

func sanHuiSeasonIndex(zhi ganzhi.Zhi) int {
	return ((int(zhi) - int(ganzhi.ZhiYin) + 12) % 12) / 3
}

func addGouJiao(bz ganzhi.Bazi, nianZhi ganzhi.Zhi, nianGan ganzhi.Gan, gender ganzhi.Gender) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	ahead := zhiOffset(nianZhi, 3)
	behind := zhiOffset(nianZhi, -3)
	gouShen, jiaoShen := ahead, behind
	if !yangMaleOrYinFemale(nianGan, gender) {
		gouShen, jiaoShen = behind, ahead
	}
	for pi, p := range zhus {
		if p.Zhi == gouShen {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "勾神",
				Category:    ShenShaCategoryXiong,
				Description: "年支前后三辰按性别立勾；官讼断语不作为已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.branch.gou_shen"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.branch.gou_shen"),
			})
		}
		if p.Zhi == jiaoShen {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "绞神",
				Category:    ShenShaCategoryXiong,
				Description: "年支前后三辰按性别立绞；羁绊断语不作为已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.branch.jiao_shen"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.branch.jiao_shen"),
			})
		}
	}
	return out
}

func addYuanChen(bz ganzhi.Bazi, nianZhi ganzhi.Zhi, nianGan ganzhi.Gan, gender ganzhi.Gender) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	ycBranch := yuanChenZhi(nianZhi, nianGan, gender)
	for pi, p := range zhus {
		if p.Zhi == ycBranch {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "元辰",
				Category:    ShenShaCategoryXiong,
				Description: "年支冲位按性别前后一位；动摇凶断不作为已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.branch.yuan_chen"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.branch.yuan_chen"),
			})
		}
	}
	return out
}

func addXueRen(bz ganzhi.Bazi, riYuan ganzhi.Gan) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	for pi, p := range zhus {
		if xueRenLookup[riYuan] == p.Zhi {
			out[pi] = append(out[pi], ShenShaProjection{
				Name:        "血刃",
				Category:    ShenShaCategoryXiong,
				Description: "十干禄前一辰命中；血光外伤断语不作为已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.stem.xue_ren"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.stem.xue_ren"),
			})
		}
	}
	return out
}

func addSiFei(bz ganzhi.Bazi, seasonIdx int) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	siFeiZhus := [4][]ganZhiPair{
		{{7, 9}, {8, 10}}, {{9, 1}, {10, 12}}, {{1, 3}, {2, 4}}, {{3, 7}, {4, 6}},
	}
	if seasonIdx < 0 || seasonIdx >= 4 {
		return out
	}
	for _, pair := range siFeiZhus[seasonIdx] {
		if zhus[2].Gan == pair.gan && zhus[2].Zhi == pair.zhi {
			out[2] = append(out[2], ShenShaProjection{
				Name:        "四废",
				Category:    ShenShaCategoryXiong,
				Description: "日柱值正四废日；凶断不作已完成判断",
				RuleID:      ruleIDPtr("bazi.shensha.natal.day.si_fei"),
				Basis:       shenshaEvidencePtr("bazi.shensha.natal.day.si_fei"),
			})
		}
	}
	return out
}

func addShiEDaBai(bz ganzhi.Bazi) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	if _, ok := shiEDaBai[ganzhi.SixtyCycleIndex(zhus[2].Gan, zhus[2].Zhi)]; ok {
		out[2] = append(out[2], ShenShaProjection{
			Name: "十恶大败", Category: ShenShaCategoryXiong, Description: "日柱值禄入空亡；吉神贵气相扶不作凶断",
			RuleID: ruleIDPtr("bazi.shensha.natal.day.shi_e_da_bai"),
			Basis:  shenshaEvidencePtr("bazi.shensha.natal.day.shi_e_da_bai"),
		})
	}
	return out
}

func appendShenShaByGanLookup(bz ganzhi.Bazi, s ganzhi.Gan, lookup map[ganzhi.Gan][]ganzhi.Zhi, name ShenShaName, cat ShenShaCategory, desc, ruleID string) [4][]ShenShaProjection {
	var out [4][]ShenShaProjection
	zhus := bz.Slice()
	targets, ok := lookup[s]
	if !ok {
		return out
	}
	for pi, p := range zhus {
		for _, t := range targets {
			if p.Zhi == t {
				out[pi] = append(out[pi], ShenShaProjection{
					Name: name, Category: cat, Description: desc,
					RuleID: ruleIDPtr(ruleID), Basis: shenshaEvidencePtr(ruleID),
				})
			}
		}
	}
	return out
}

// VoidPalaces returns pillar indices whose zhi fall in the void (空亡)
// of the day pillar's 旬.

func voidPalaces(bz ganzhi.Bazi) []int {
	sbIdx := ganzhi.SixtyCycleIndex(bz.Ri.Gan, bz.Ri.Zhi)
	xunIdx := sbIdx / 10

	voidPairs := [6][2]ganzhi.Zhi{
		{11, 12}, {9, 10}, {7, 8}, {5, 6}, {3, 4}, {1, 2},
	}
	v1, v2 := voidPairs[xunIdx][0], voidPairs[xunIdx][1]

	var hits []int
	for pi, p := range bz.Slice() {
		b := p.Zhi
		if b == v1 || b == v2 {
			hits = append(hits, pi)
		}
	}
	return hits
}

// computeDynamicShenSha computes flow shensha triggered by an external zhi
// against the natal year and day branches. The scope is part of the rule ID,
// because a flow-year hit and flow-month hit are separate production facts.

func computeDynamicShenSha(scope ShenShaFlowScope, b ganzhi.Zhi, nianZhi, riBranch ganzhi.Zhi, riYuan ganzhi.Gan) []ShenShaProjection {
	var result []ShenShaProjection
	seen := map[ShenShaName]bool{}
	addRule := func(ruleID string, name ShenShaName, cat ShenShaCategory, desc string) {
		if !seen[name] {
			seen[name] = true
			result = append(result, ShenShaProjection{
				Name: name, Category: cat, Description: desc,
				RuleID: ruleIDPtr(ruleID), Basis: shenshaEvidencePtr(ruleID),
			})
		}
	}
	// 三合局系神煞（桃花/驿马/华盖/劫煞/灾煞）——年支+日支双查（《三命通会》年支/日支桃花驿马）

	for _, rb := range []ganzhi.Zhi{nianZhi, riBranch} {
		if tb, ok := taohuaZhiMap[rb]; ok && tb == b {
			addRule(flowShenShaRuleID(scope, "triad.taohua"), "桃花", ShenShaCategoryZhongXing, "流运支命中桃花；断语不作为已完成判断")
		}
		if tb, ok := yimaZhiMap[rb]; ok && tb == b {
			addRule(flowShenShaRuleID(scope, "triad.yima"), "驿马", ShenShaCategoryZhongXing, "流运支命中驿马；断语不作为已完成判断")
		}
		if tb, ok := huagaiZhiMap[rb]; ok && tb == b {
			addRule(flowShenShaRuleID(scope, "triad.huagai"), "华盖", ShenShaCategoryZhongXing, "流运支命中华盖；断语不作为已完成判断")
		}
		if js, ok := jieshaZhi[rb]; ok && js == b {
			addRule(flowShenShaRuleID(scope, "triad.jiesha"), "劫煞", ShenShaCategoryXiong, "流运支命中劫煞；断语不作为已完成判断")
		}
		if zs, ok := zaishaZhi[rb]; ok && zs == b {
			addRule(flowShenShaRuleID(scope, "triad.zaisha"), "灾煞", ShenShaCategoryXiong, "流运支命中灾煞；断语不作为已完成判断")
		}
	}
	// 红鸾/天喜——仅年支查（红鸾属年支体系，日支不取）

	if hl, ok := hongluanLookup[nianZhi]; ok && hl == b {
		addRule(flowShenShaRuleID(scope, "branch.hong_luan"), "红鸾", ShenShaCategoryJi, "流运支命中年支红鸾；断语不作为已完成判断")
	}
	if tx, ok := tianxiLookup[nianZhi]; ok && tx == b {
		addRule(flowShenShaRuleID(scope, "branch.tian_xi"), "天喜", ShenShaCategoryJi, "流运支命中年支天喜；断语不作为已完成判断")
	}
	// 天乙贵人/羊刃——按日干

	if targets, ok := tianYiLookup[riYuan]; ok {
		for _, t := range targets {
			if t == b {
				addRule(flowShenShaRuleID(scope, "stem.tian_yi"), "天乙贵人", ShenShaCategoryJi, "流运支命中日干天乙贵人；断语不作为已完成判断")
				break
			}
		}
	}
	if yr, ok := yangRenLookup[riYuan]; ok && yr == b {
		addRule(flowShenShaRuleID(scope, "stem.yang_ren"), "羊刃", ShenShaCategoryXiong, "流运支命中日干羊刃；断语不作为已完成判断")
	}

	if result == nil {
		return []ShenShaProjection{}
	}
	return result
}

// computeAnnualShenSha 值年神煞（《协纪辨方书》——按太岁/流年支查表，命局四柱逢煞支即应）。
// 病符=太岁后1辰、丧门=前2辰、吊客=后2辰、大耗（岁破）=对冲。白虎查表有版本争议，不做。

func computeAnnualShenSha(b ganzhi.Zhi, bz ganzhi.Bazi) []ShenShaProjection {
	annual := []struct {
		name   ShenShaName
		zhi    ganzhi.Zhi
		ruleID string
		desc   string
	}{
		{"病符", zhiOffset(b, -1), "bazi.shensha.flow.annual.branch.bing_fu", "流年支命中病符位；凶断不作为已完成判断"},
		{"丧门", zhiOffset(b, +2), "bazi.shensha.flow.annual.branch.sang_men", "流年支命中丧门位；凶断不作为已完成判断"},
		{"吊客", zhiOffset(b, -2), "bazi.shensha.flow.annual.branch.diao_ke", "流年支命中吊客位；凶断不作为已完成判断"},
		{"大耗", zhiOffset(b, +6), "bazi.shensha.flow.annual.branch.da_hao", "流年支命中大耗位；凶断不作为已完成判断"},
	}
	var result []ShenShaProjection
	seen := map[ShenShaName]bool{}
	for _, a := range annual {
		for _, p := range bz.Slice() {
			if p.Zhi == a.zhi && !seen[a.name] {
				seen[a.name] = true
				result = append(result, ShenShaProjection{
					Name:        a.name,
					Category:    ShenShaCategoryXiong,
					Description: a.desc,
					RuleID:      ruleIDPtr(a.ruleID),
					Basis:       shenshaEvidencePtr(a.ruleID),
				})
				break
			}
		}
	}
	if result == nil {
		return []ShenShaProjection{}
	}
	return result
}

// zhiOffset 地支循环偏移（z 后移 n 位，n 可为负）。

func zhiOffset(z ganzhi.Zhi, n int) ganzhi.Zhi {
	return ganzhi.Zhi((int(z)-1+n+120)%12 + 1)
}

func yuanChenZhi(nianZhi ganzhi.Zhi, nianGan ganzhi.Gan, gender ganzhi.Gender) ganzhi.Zhi {
	for _, p := range ganzhi.ChongTable() {
		if p.A == nianZhi {
			return yuanChenOffset(p.B, nianGan, gender)
		}
		if p.B == nianZhi {
			return yuanChenOffset(p.A, nianGan, gender)
		}
	}
	return 0
}

// yuanChenOffset applies the gender-aware offset to the clash zhi.
// 阳男阴女取冲前一位；阴男阳女取冲后一位（《三命通会·论元辰》）。

func yuanChenOffset(chongZhi ganzhi.Zhi, nianGan ganzhi.Gan, gender ganzhi.Gender) ganzhi.Zhi {
	if yangMaleOrYinFemale(nianGan, gender) {
		return chongZhi%12 + 1
	}
	return (chongZhi-2+12)%12 + 1
}

func yangMaleOrYinFemale(nianGan ganzhi.Gan, gender ganzhi.Gender) bool {
	yangYear := ganzhi.GanYinYang(nianGan) == ganzhi.Yang
	return yangYear == (gender == ganzhi.Male)
}
