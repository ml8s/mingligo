package ganzhi

import "slices"

func inZhiList(zhi []Zhi, b Zhi) bool {
	return slices.Contains(zhi, b)
}

// -- gan interactions --

// IsGanHe returns true if the two gan form a 天干五合 pair.
func IsGanHe(a, b Gan) bool {
	for _, p := range GanHeTable() {
		if (a == p.A && b == p.B) || (a == p.B && b == p.A) {
			return true
		}
	}
	return false
}

// IsGanChong returns true if the two gan form a 天干相冲 pair.
func IsGanChong(a, b Gan) bool {
	for _, p := range GanChongTable() {
		if (a == p.A && b == p.B) || (a == p.B && b == p.A) {
			return true
		}
	}
	return false
}

// IsZhiHe returns true if the two zhi form a 地支六合 pair.
func IsZhiHe(a, b Zhi) bool {
	for _, p := range ZhiHeTable() {
		if (a == p.A && b == p.B) || (a == p.B && b == p.A) {
			return true
		}
	}
	return false
}

// IsTripleHe returns true if the two zhi belong to the same 三合 group.
// IsTripleHui returns true if the two zhi belong to the same 三会 group.

// ChongZhi returns the zhi that forms a 六冲 pair with z (子↔午, 丑↔未, ...).
func ChongZhi(z Zhi) Zhi {
	return Zhi((int(z)+5)%12 + 1)
}

// IsLiuChong returns true if the two zhi form a 六冲 pair.
func IsLiuChong(a, b Zhi) bool {
	for _, p := range ChongTable() {
		if (a == p.A && b == p.B) || (a == p.B && b == p.A) {
			return true
		}
	}
	return false
}

// IsXing returns true if the two zhi are in a 相刑 relation.
func IsXing(a, b Zhi) bool {
	for _, x := range XingTable() {
		if x.Type == XingKindZi {
			if a == b && inZhiList(x.Zhi, a) {
				return true
			}
		} else if a != b {
			if inZhiList(x.Zhi, a) && inZhiList(x.Zhi, b) {
				return true
			}
		}
	}
	return false
}

// IsHai returns true if the two zhi form a 六害 pair.
func IsHai(a, b Zhi) bool {
	for _, p := range HaiTable() {
		if (a == p.A && b == p.B) || (a == p.B && b == p.A) {
			return true
		}
	}
	return false
}
