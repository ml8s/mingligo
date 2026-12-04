package ziwei

// Bond is the cross-chart palace-pair facts for two紫微 charts.
type Bond struct {
	MingGong BondPalacePair `json:"ming_gong"`
	FuQiGong BondPalacePair `json:"fu_qi_gong"`
	ZiNvGong BondPalacePair `json:"zi_nv_gong"`
}

// BondPalacePair holds the same palace from both charts plus their relation.
type BondPalacePair struct {
	A      BondPalaceFacts `json:"a"`
	B      BondPalaceFacts `json:"b"`
	Status string          `json:"status"`
}

// ComputeBond returns side-by-side natal palace facts. It deliberately does
// not project one chart's stars or SiHua into the other chart: such cross-chart
// placement is not treated here as a stable classical Ziwei rule.
func ComputeBond(a, b BondSideFacts) Bond {
	return Bond{
		MingGong: bondPalacePair(a.MingGong, b.MingGong, gongMing),
		FuQiGong: bondPalacePair(a.FuQiGong, b.FuQiGong, gongFuQi),
		ZiNvGong: bondPalacePair(a.ZiNvGong, b.ZiNvGong, gongZiNv),
	}
}

func bondPalacePair(aPalace, bPalace BondPalaceFacts, kind GongIndex) BondPalacePair {
	return BondPalacePair{
		A:      aPalace,
		B:      bPalace,
		Status: pairStatus(kind, aPalace.MajorStars, bPalace.MajorStars),
	}
}

func pairStatus(palace GongIndex, aStars, bStars []StarIndex) string {
	switch palace {
	case gongFuQi:
		return spouseStatus(aStars, bStars)
	case gongZiNv:
		return childStatus(aStars, bStars)
	case gongMing:
		return mingStatus(aStars, bStars)
	}
	return ""
}

// mingStatus describes both sides' 命宫 major-star presence — a classical
// first lens in Ziwei 合婚 (命宫为主，夫妻宫为应). It is a direct fact statement,
// not an auspiciousness verdict.
func mingStatus(aStars, bStars []StarIndex) string {
	switch {
	case len(aStars) == 0 && len(bStars) == 0:
		return "双方命宫皆无主星，按紫微通例借对宫主星观察"
	case len(bStars) == 0:
		return "A方命宫有主星，B方命宫无主星，按通例借对宫"
	case len(aStars) == 0:
		return "A方命宫无主星，按通例借对宫；B方命宫有主星"
	default:
		return "双方命宫皆有主星"
	}
}

func spouseStatus(aStars, bStars []StarIndex) string {
	switch {
	case len(aStars) == 0 && len(bStars) == 0:
		return "双方夫妻宫皆无主星，按紫微通例借对宫主星观察"
	case len(bStars) == 0:
		return "A方夫妻宫有主星，B方夫妻宫无主星，按通例借对宫"
	case len(aStars) == 0:
		return "A方夫妻宫无主星，按通例借对宫；B方夫妻宫有主星"
	default:
		return "双方夫妻宫皆有主星"
	}
}

func childStatus(aStars, bStars []StarIndex) string {
	switch {
	case len(aStars) == 0 && len(bStars) == 0:
		return "双方子女宫皆无主星，按紫微通例借对宫主星观察"
	case len(bStars) == 0:
		return "A方子女宫有主星，B方子女宫无主星，按通例借对宫"
	case len(aStars) == 0:
		return "A方子女宫无主星，按通例借对宫；B方子女宫有主星"
	default:
		return "双方子女宫皆有主星"
	}
}
