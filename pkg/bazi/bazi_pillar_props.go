package bazi

import "github.com/ml8s/mingligo/pkg/ganzhi"

// selfHePillars records the pillar self-transformation groups explicitly named
// in 《三命通会·卷二·论十干化气》: 壬午、丁亥、戊子、甲午、辛巳、癸巳. The
// text explains the rule as the day stem combining with the matching hidden
// stem in its own 禄 branch. Modern hidden-stem extrapolations are deliberately
// not mixed into this classical set.
var selfHePillars = map[ganzhi.Gan][]ganzhi.Zhi{
	ganzhi.GanJia:  {ganzhi.ZhiWu},  // 甲午
	ganzhi.GanDing: {ganzhi.ZhiHai}, // 丁亥
	ganzhi.GanWu:   {ganzhi.ZhiZi},  // 戊子
	ganzhi.GanXin:  {ganzhi.ZhiSi},  // 辛巳
	ganzhi.GanRen:  {ganzhi.ZhiWu},  // 壬午
	ganzhi.GanGui:  {ganzhi.ZhiSi},  // 癸巳
}

// isSelfHe returns true if the pillar is one of the 干支自合 pillars.
func isSelfHe(p ganzhi.Zhu) bool {
	zhis, ok := selfHePillars[p.Gan]
	if !ok {
		return false
	}
	for _, z := range zhis {
		if z == p.Zhi {
			return true
		}
	}
	return false
}

// selfHeName returns the 干支自合 description string (e.g. "甲己合").
func selfHeName(p ganzhi.Zhu) string {
	if !isSelfHe(p) {
		return NoSelfHeName
	}
	hs := ganzhi.CangGanForZhi(p.Zhi)
	for _, h := range hs.Slice() {
		if h != nil && isGanHePair(p.Gan, *h) {
			return ganzhi.GanName(p.Gan) + ganzhi.GanName(*h) + "合"
		}
	}
	return NoSelfHeName
}

func isGanHePair(a, b ganzhi.Gan) bool { return ganzhi.IsGanHe(a, b) }

// isKuiGang checks if the pillar is a 魁罡 day pillar.
// 魁罡: 庚辰, 庚戌, 壬辰, 戊戌.
func isKuiGang(p ganzhi.Zhu) bool {
	s, b := int(p.Gan), int(p.Zhi)
	return (s == 7 && b == 5) || // 庚辰
		(s == 7 && b == 11) || // 庚戌
		(s == 9 && b == 5) || // 壬辰
		(s == 5 && b == 11) // 戊戌
}

// sanQiType checks if the four-pillar gan sequence contains a 三奇贵人 pattern.
// 三奇要求三干在年-月-日-时（或时-日-月-年）中顺次/逆次连续排列：
// 天上三奇（甲戊庚）、地下三奇（乙丙丁）、人中三奇（壬癸辛）。
// 仅"集齐"而不连续（如甲年庚月戊日）不构成三奇。
func sanQiType(bz ganzhi.Bazi) SanQiKind {
	zhus := bz.Slice()
	gan := [4]int{}
	for i, p := range zhus {
		if s := int(p.Gan); s >= 1 && s <= 10 {
			gan[i] = s
		}
	}
	patterns := []struct {
		kind    SanQiKind
		a, b, c int
	}{
		{sanQiTianShang, 1, 5, 7}, // 甲戊庚
		{sanQiDiXia, 2, 3, 4},     // 乙丙丁
		{sanQiRenZhong, 9, 10, 8}, // 壬癸辛
	}
	for _, pat := range patterns {
		for start := 0; start <= 1; start++ { // 年-月-日 或 月-日-时 两个三元组
			s0, s1, s2 := gan[start], gan[start+1], gan[start+2]
			if (s0 == pat.a && s1 == pat.b && s2 == pat.c) || // 顺次
				(s0 == pat.c && s1 == pat.b && s2 == pat.a) { // 逆次
				return pat.kind
			}
		}
	}
	return sanQiNone
}
