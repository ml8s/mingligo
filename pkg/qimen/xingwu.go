package qimen

import "github.com/ml8s/mingligo/pkg/ganzhi"

// XingInteraction holds star-gong interaction data.

type XingInteraction struct {
	Star       string `json:"xing"`
	Gong       string `json:"gong"`
	Name       string `json:"name"`
	Meaning    string `json:"meaning"`
	Auspicious bool   `json:"auspicious"`
}

// computeXingInteractions returns star-gong 克应 for each gong.

func computeXingInteractions(board Board) []XingInteraction {
	result := []XingInteraction{}
	for i := 0; i < 9; i++ {
		p := board.GongWei[i]
		for _, item := range p.TianPan {
			key := [2]int{int(item.Star), i}
			if entry, ok := xingGongTable[key]; ok {
				entry.Name = xingInteractionName(item.Star, GongIndex(i+1))
				result = append(result, entry)
			}
		}
	}
	return result
}

func xingInteractionName(star StarIndex, gong GongIndex) string {
	if gong == GongZhong {
		return ganzhi.DecodeWuxing(starWuxing(star)) + "星入中宫"
	}
	return ganzhi.DecodeWuxing(starWuxing(star)) + "星入" + ganzhi.DecodeWuxing(palaceWuxing(gong)) + "宫"
}

// XingGongWuXing represents 五行关系 of a star in a gong.

type XingGongWuXing struct {
	Star             StarIndex `json:"xing"`
	Gong             GongIndex `json:"gong"`
	Relation         string    `json:"relation"`
	RelationName     string    `json:"relation_name"`
	TraditionalLabel string    `json:"traditional_label"`
}

// computeXingGongWuXing computes the 五行关系 for each star in the board.

func computeXingGongWuXing(board Board) []XingGongWuXing {
	result := []XingGongWuXing{}
	for i, p := range board.GongWei {
		for _, item := range p.TianPan {
			relation := xingGongRelation(item.Star, GongIndex(i+1))
			result = append(result, XingGongWuXing{
				Star: item.Star, Gong: GongIndex(i + 1),
				Relation: decodeWuxingRelation(relation), RelationName: wuxingRelations[relation].Name,
				TraditionalLabel: wuxingRelations[relation].TraditionalLabel,
			})
		}
	}
	return result
}

// starWuxing returns the element of a star.

func starWuxing(s StarIndex) ganzhi.Wuxing {
	if s >= 1 && int(s) <= len(starWuxingTable) {
		return starWuxingTable[int(s)-1]
	}
	return 0
}

func xingGongRelation(star StarIndex, palace GongIndex) WuxingRelation {
	starElem := starWuxing(star)
	palElem := palaceWuxing(palace)
	if starElem == palElem {
		return wrSame
	}
	switch {
	case ganzhi.Sheng(palElem, starElem):
		return wrGongGeneratesXing
	case ganzhi.Sheng(starElem, palElem):
		return wrXingGeneratesGong
	case ganzhi.Ke(starElem, palElem):
		return wrXingControlsGong
	default:
		return wrGongControlsXing
	}
}
