package liuyao

import (
	"fmt"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// Pattern 特殊格局
type Pattern struct {
	Type     PatternType       `json:"ge_ju_kind"` // 格局类型
	SubType  PatternSubType    `json:"sub_type"`   // 子类型（如真空/假空）
	Position int               `json:"position"`   // 相关爻位（0=全卦）
	IsTrue   bool              `json:"is_true"`    // 结构是否有实质效力（空破区分真假，其余表示已成立）
	Basis    evidence.Evidence `json:"basis"`      // 本条格局的行级依据
}

// patternEvidenceID maps one output pattern to its auditable rule row.
func patternEvidenceID(typ PatternType) (string, error) {
	switch typ {
	case PatternXunKong:
		return "liuyao.patterns.xun_kong", nil
	case PatternYuePo:
		return "liuyao.patterns.yue_po", nil
	case PatternFeiFu:
		return "liuyao.patterns.fei_fu", nil
	case PatternJinTui:
		return "liuyao.patterns.jin_tui", nil
	case PatternChongHe:
		return "liuyao.patterns.chong_he", nil
	case PatternFanYin:
		return "liuyao.patterns.fan_yin", nil
	case PatternFuYin:
		return "liuyao.patterns.fu_yin", nil
	case PatternSuiGuiRuMu:
		return "liuyao.patterns.sui_gui_ru_mu", nil
	case PatternDuFa, PatternDuJing:
		return "liuyao.patterns.du_fa_du_jing", nil
	case PatternLiangXian:
		return "liuyao.patterns.liang_xian", nil
	default:
		return "", fmt.Errorf("liuyao: unknown pattern type %q", typ)
	}
}

// newPattern fails closed: a pattern fact cannot exist without its evidence.
func newPattern(typ PatternType, sub PatternSubType, position int, isTrue bool) Pattern {
	id, err := patternEvidenceID(typ)
	if err != nil {
		return Pattern{Type: typ, SubType: sub, Position: position, IsTrue: isTrue}
	}
	fact, err := evidenceBundle.Fact(id)
	if err != nil {
		return Pattern{Type: typ, SubType: sub, Position: position, IsTrue: isTrue}
	}
	return Pattern{
		Type: typ, SubType: sub, Position: position, IsTrue: isTrue,
		Basis: fact.Evidence,
	}
}

// jinShenTable 固定进神同五行地支顺行；不用五行生克近似。

var jinShenTable = map[ganzhi.Zhi]ganzhi.Zhi{
	ganzhi.ZhiHai:  ganzhi.ZhiZi,  // 亥化子：进
	ganzhi.ZhiYin:  ganzhi.ZhiMao, // 寅化卯：进
	ganzhi.ZhiSi:   ganzhi.ZhiWu,  // 巳化午：进
	ganzhi.ZhiShen: ganzhi.ZhiYou, // 申化酉：进
	ganzhi.ZhiChou: ganzhi.ZhiChen,
	ganzhi.ZhiChen: ganzhi.ZhiWei,
	ganzhi.ZhiWei:  ganzhi.ZhiXu,
	ganzhi.ZhiXu:   ganzhi.ZhiChou,
}

// tuiShenTable 固定退神同五行地支逆行；不用五行生克近似。

var tuiShenTable = map[ganzhi.Zhi]ganzhi.Zhi{
	ganzhi.ZhiZi:   ganzhi.ZhiHai,  // 子化亥：退
	ganzhi.ZhiMao:  ganzhi.ZhiYin,  // 卯化寅：退
	ganzhi.ZhiWu:   ganzhi.ZhiSi,   // 午化巳：退
	ganzhi.ZhiYou:  ganzhi.ZhiShen, // 酉化申：退
	ganzhi.ZhiChen: ganzhi.ZhiChou,
	ganzhi.ZhiWei:  ganzhi.ZhiChen,
	ganzhi.ZhiXu:   ganzhi.ZhiWei,
	ganzhi.ZhiChou: ganzhi.ZhiXu,
}

// ComputePatterns 计算所有特殊格局

func computePatterns(p Chart, yongShen YongShen) []Pattern {
	patterns := []Pattern{}

	// 旬空

	patterns = append(patterns, computeXunKong(p, yongShen)...)

	// 月破

	patterns = append(patterns, computeYuePo(p, yongShen)...)

	// 飞伏

	patterns = append(patterns, computeFeiFu(p, yongShen)...)

	// 进退神

	patterns = append(patterns, computeJinTui(p, yongShen)...)

	// 六冲/六合

	patterns = append(patterns, computeChongHe(p, yongShen)...)

	// 反吟/伏吟

	patterns = append(patterns, computeFanFuYin(p, yongShen)...)

	// 随鬼入墓

	patterns = append(patterns, computeSuiGuiRuMu(p, yongShen)...)

	// 独发/独静

	patterns = append(patterns, computeDuFaDuJing(p, yongShen)...)

	// 用神两现

	patterns = append(patterns, computeLiangXian(p, yongShen)...)

	return patterns
}

// computeXunKong 计算旬空格局

func computeXunKong(p Chart, yongShen YongShen) []Pattern {
	var patterns []Pattern

	// 用神爻位

	yongPos := p.findYongShen(yongShen)
	if yongPos == 0 {
		return patterns
	}

	// 检查用神是否旬空

	isXunKong := false
	for _, z := range p.XunKong {
		if p.Lines[yongPos-1].Zhi == z {
			isXunKong = true
			break
		}
	}

	if !isXunKong {
		return patterns
	}

	line := p.Lines[yongPos-1]
	isWang := p.WangShuai[yongPos-1] == ganzhi.WSWang || p.WangShuai[yongPos-1] == ganzhi.WSXiang
	support := []string{}
	if isWang {
		support = append(support, "旺相")
	}
	if line.DongSelf {
		support = append(support, "发动")
	}
	if line.DongSheng {
		support = append(support, "动爻生扶")
	}
	if p.dayRelationHas(yongPos, DaySheng, DayFu) {
		support = append(support, "日建生扶")
	}
	isTrueVacant := len(support) == 0
	subType := "假空"
	if isTrueVacant {
		subType = "真空"
	}

	patterns = append(patterns, newPattern(
		PatternXunKong, PatternSubType(subType), yongPos, isTrueVacant,
	))

	return patterns
}

// computeYuePo 计算月破格局

func computeYuePo(p Chart, yongShen YongShen) []Pattern {
	var patterns []Pattern

	yongPos := p.findYongShen(yongShen)
	if yongPos == 0 {
		return patterns
	}

	// 检查用神是否月破

	if !p.Lines[yongPos-1].YuePo {
		return patterns
	}

	line := p.Lines[yongPos-1]
	isDong := line.DongSelf
	isWang := p.WangShuai[yongPos-1] == ganzhi.WSWang || p.WangShuai[yongPos-1] == ganzhi.WSXiang
	deSheng := line.DongSheng || p.dayRelationHas(yongPos, DaySheng, DayFu, DayHe)
	if line.DongSelf && len(p.BianLines) == 6 && ganzhi.Sheng(p.BianLines[yongPos-1].Wuxing, line.Wuxing) {
		deSheng = true
	}

	// 判断真假破：仅「休囚静爻月破」为真破，其余（旺相动爻/旺相得生/有救应）为假破。

	isTruePo := false
	subType := "假破"
	if !isWang && !isDong && !deSheng {
		isTruePo = true
		subType = "真破"
	}

	patterns = append(patterns, newPattern(
		PatternYuePo, PatternSubType(subType), yongPos, isTruePo,
	))

	return patterns
}

// computeFeiFu 计算飞伏格局

func computeFeiFu(p Chart, yongShen YongShen) []Pattern {
	var patterns []Pattern

	yongPos := p.findYongShen(yongShen)
	if yongPos != 0 {
		// 用神在本卦，无飞伏

		return patterns
	}

	fuShenAll := p.findFuShenAll(yongShen)
	if len(fuShenAll) == 0 {
		return patterns
	}
	for _, fuShen := range fuShenAll {
		fuZhi := fuShen.Zhi
		flying := p.Lines[fuShen.Position-1]
		relation := feiFuRelation(flying.Wuxing, ganzhi.ZhiWuxing(fuZhi))
		patterns = append(patterns, newPattern(
			PatternFeiFu, PatternSubType(decodeFeiFuRelation(relation)), fuShen.Position, true,
		))
	}

	return patterns
}

// computeJinTui 计算进退神

func computeJinTui(p Chart, yongShen YongShen) []Pattern {
	var patterns []Pattern

	yongPos := p.findYongShen(yongShen)
	if yongPos == 0 {
		return patterns
	}

	// 检查是否动爻

	if !p.Lines[yongPos-1].Type.IsChanging() {
		return patterns
	}

	// 检查变爻

	if len(p.BianLines) == 0 {
		return patterns
	}

	bianLine := p.BianLines[yongPos-1]
	benLine := p.Lines[yongPos-1]

	// 进退神只认同一五行地支的顺行 / 逆行；其他变爻不构成候选。

	subType := ""
	if next, ok := jinShenTable[benLine.Zhi]; ok && next == bianLine.Zhi {
		subType = "进神"
	} else if prev, ok := tuiShenTable[benLine.Zhi]; ok && prev == bianLine.Zhi {
		subType = "退神"
	}

	if subType != "" {
		patterns = append(patterns, newPattern(
			PatternJinTui, PatternSubType(subType), yongPos, true,
		))
	}

	return patterns
}

// computeChongHe 计算六冲/六合

func computeChongHe(p Chart, _ YongShen) []Pattern {
	var patterns []Pattern

	// 检查卦体六冲

	isLiuChong := false
	isLiuHe := false

	// 本卦六冲检查

	if p.BenGua.isLiuChong() {
		isLiuChong = true
		patterns = append(patterns, newPattern(PatternChongHe, "六冲", 0, true))
	}

	// 本卦六合检查

	if p.BenGua.isLiuHe() {
		isLiuHe = true
		patterns = append(patterns, newPattern(PatternChongHe, "六合", 0, true))
	}
	if p.BianGua != 0 {
		benChong, benHe := p.BenGua.isLiuChong(), p.BenGua.isLiuHe()
		bianChong, bianHe := p.BianGua.isLiuChong(), p.BianGua.isLiuHe()
		for _, tc := range []struct {
			subType string
			matched bool
		}{
			{"六冲变六合", benChong && bianHe},
			{"六合变六冲", benHe && bianChong},
			{"六冲变六冲", benChong && bianChong},
			{"六合变六合", benHe && bianHe},
		} {
			if tc.matched {
				patterns = append(patterns, newPattern(
					PatternChongHe, PatternSubType(tc.subType), 0, true,
				))
			}
		}
	}

	// 冲合不同时出现

	if isLiuChong && isLiuHe {
		// 冲合并见，按六冲处理

		patterns = patterns[:len(patterns)-1]
	}

	return patterns
}

// computeFanFuYin 计算爻变与卦变的反吟、伏吟。
// 《增删卜易·反伏章》分别论述“内卦反伏”“外卦反伏”“内外反伏”，并以
// “反吟有冲有克”“伏吟……忧郁呻吟”区分二类：反吟取动爻变支六冲，
// 伏吟取动爻变支同支。静爻保留本支，不构成动变反伏。

func computeFanFuYin(p Chart, _ YongShen) []Pattern {
	var patterns []Pattern

	if len(p.BianLines) > 0 {
		for _, position := range p.DongYao {
			line := p.Lines[position-1]
			bianLine := p.BianLines[position-1]
			switch {
			case line.Zhi == bianLine.Zhi:
				patterns = append(patterns, newPattern(PatternFuYin, "伏吟", 0, true))
			case ganzhi.IsLiuChong(line.Zhi, bianLine.Zhi):
				patterns = append(patterns, newPattern(PatternFanYin, "反吟", 0, true))
			}
		}
	}

	// 卦变反伏必须以本卦范围内的动爻为准。静爻虽在变卦里保留原支，
	// 但不能拿来补足内卦、外卦或全卦的范围。

	innerFuYin := fanFuYinScope(p, 0, 3, PatternFuYin)
	outerFuYin := fanFuYinScope(p, 3, 6, PatternFuYin)
	innerFanYin := fanFuYinScope(p, 0, 3, PatternFanYin)
	outerFanYin := fanFuYinScope(p, 3, 6, PatternFanYin)

	if innerFuYin && outerFuYin {
		patterns = append(patterns, newPattern(PatternFuYin, "全卦伏吟", 0, true))
	} else {
		if innerFuYin {
			patterns = append(patterns, newPattern(PatternFuYin, "内卦伏吟", 0, true))
		}
		if outerFuYin {
			patterns = append(patterns, newPattern(PatternFuYin, "外卦伏吟", 0, true))
		}
	}

	if innerFanYin && outerFanYin {
		patterns = append(patterns, newPattern(PatternFanYin, "全卦反吟", 0, true))
	} else {
		if innerFanYin {
			patterns = append(patterns, newPattern(PatternFanYin, "内卦反吟", 0, true))
		}
		if outerFanYin {
			patterns = append(patterns, newPattern(PatternFanYin, "外卦反吟", 0, true))
		}
	}

	return patterns
}

// fanFuYinScope 判断一个经卦是否整段发动且统一构成伏吟或反吟。

func fanFuYinScope(p Chart, start, end int, kind PatternType) bool {
	if len(p.BianLines) == 0 {
		return false
	}
	moving := make(map[int]bool, len(p.DongYao))
	for _, position := range p.DongYao {
		moving[position] = true
	}
	for i := start; i < end; i++ {
		if !moving[i+1] {
			return false
		}
		line, bianLine := p.Lines[i], p.BianLines[i]
		same := line.Zhi == bianLine.Zhi
		chong := ganzhi.IsLiuChong(line.Zhi, bianLine.Zhi)
		if (kind == PatternFuYin && !same) || (kind == PatternFanYin && !chong) {
			return false
		}
	}
	return true
}

// computeSuiGuiRuMu 计算随鬼入墓

func computeSuiGuiRuMu(p Chart, yongShen YongShen) []Pattern {
	var patterns []Pattern

	yongPos := p.findYongShen(yongShen)
	if yongPos == 0 {
		return patterns
	}

	line := p.Lines[yongPos-1]
	if !line.MuKu || len(line.MuKuTypes) == 0 {
		return patterns
	}
	for _, source := range line.MuKuTypes {
		patterns = append(patterns, newPattern(
			PatternSuiGuiRuMu, PatternSubType(muKuSourceLabel(source)), yongPos, true,
		))
	}

	return patterns
}

// computeDuFaDuJing 计算独发/独静

func computeDuFaDuJing(p Chart, _ YongShen) []Pattern {
	var patterns []Pattern

	dongCount := len(p.DongYao)

	// 独发：五静一动

	if dongCount == 1 {
		patterns = append(patterns, newPattern(PatternDuFa, "独发", p.DongYao[0], true))
	}

	// 独静：五动一静

	if dongCount == 5 {
		// 找静爻

		for i := 1; i <= 6; i++ {
			isDong := false
			for _, pos := range p.DongYao {
				if pos == i {
					isDong = true
					break
				}
			}
			if !isDong {
				patterns = append(patterns, newPattern(PatternDuJing, "独静", i, true))
				break
			}
		}
	}

	return patterns
}

// computeLiangXian 计算用神两现

func computeLiangXian(p Chart, yongShen YongShen) []Pattern {
	var patterns []Pattern

	// 统计用神爻数

	count := 0
	for _, line := range p.Lines {
		if line.LiuQin == yongShenToLiuQinInternal(yongShen) {
			count++
		}
	}

	if count >= 2 {
		patterns = append(patterns, newPattern(PatternLiangXian, "用神两现", 0, true))
	}

	return patterns
}

// yongShenToLiuQin 将用神类型转换为六亲类型（内部使用）

func yongShenToLiuQinInternal(ys YongShen) LiuQin {
	switch ys {
	case YongFumu:
		return QinFumu
	case YongXiongDi:
		return QinXiongDi
	case YongGuanGui:
		return QinGuanGui
	case YongQiCai:
		return QinQiCai
	case YongZiSun:
		return QinZiSun
	default:
		return QinFumu
	}
}

func muKuSourceLabel(source MuKuSource) string {
	switch source {
	case MuKuDay:
		return "随鬼入日墓"
	case MuKuMoving:
		return "随鬼入动墓"
	case MuKuTransformed:
		return "随鬼化墓"
	default:
		return ""
	}
}
