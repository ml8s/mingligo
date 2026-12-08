package bazi

import "github.com/ml8s/mingligo/pkg/ganzhi"

// isSelfHe returns true if the pillar is one of the 干支自合 pillars.
func isSelfHe(p ganzhi.Zhu) bool {
	_, ok := selfHeSet[[2]int{int(p.Gan), int(p.Zhi)}]
	return ok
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

func isKuiGang(p ganzhi.Zhu) bool {
	_, ok := kuiGangSet[[2]int{int(p.Gan), int(p.Zhi)}]
	return ok
}

func sanQiType(bz ganzhi.Bazi) SanQiKind {
	zhus := bz.Slice()
	gan := [4]ganzhi.Gan{}
	for i, zhu := range zhus {
		gan[i] = zhu.Gan
	}
	for _, kind := range []SanQiKind{sanQiTianShang, sanQiDiXia, sanQiRenZhong} {
		pattern := sanQiPatternSets[kind]
		for start := 0; start <= 1; start++ { // 年-月-日 或 月-日-时 两个三元组
			s0, s1, s2 := gan[start], gan[start+1], gan[start+2]
			// 《渊海子平·论三奇贵人》以三干次序为准；倒乱不另立逆三奇。
			if s0 == pattern[0] && s1 == pattern[1] && s2 == pattern[2] {
				return kind
			}
		}
	}
	return sanQiNone
}
