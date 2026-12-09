package bazhai

import (
	"fmt"
	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"

	"github.com/ml8s/mingligo/pkg/luoshu"
)

// ── 门主灶判断 ──

// LayoutResult is the 门主灶 judgment for one dwelling.
type LayoutResult struct {
	Group      LifeGroup       `json:"group"` // 东四命/西四命
	MingGua    string          `json:"ming_gua"`
	Door       DoorStoveInfo   `json:"men"`
	Master     DoorStoveInfo   `json:"zhu"`
	Stove      DoorStoveInfo   `json:"zao"`
	Provenance []evidence.Fact `json:"evidence"`
}

// DoorStoveInfo is one door/master/stove position assessment.
type DoorStoveInfo struct {
	Direction string       `json:"direction"`
	GuaName   string       `json:"gua_name"`
	Wuxing    string       `json:"wuxing"`
	YouXing   YouXing      `json:"youxing"`
	Rating    Rating       `json:"rating"`
	GuaGroup  TrigramGroup `json:"gua_group"` // 东四卦/西四卦（命卦侧 Group 为 LifeGroup，故区分）
	Match     Match        `json:"match"`     // 吉/凶(与命卦同组不同组)
}

// ComputeLayout analyzes 门主灶 in八宅风水. Trigram inputs are domain symbols;
// display text is only produced at the boundary.
func ComputeLayout(mingGua, doorGua, masterGua, stoveGua luoshu.Trigram) (LayoutResult, error) {
	if err := Load(); err != nil {
		return LayoutResult{}, fmt.Errorf("bazhai: load: %w", err)
	}
	inputs := []struct {
		name    string
		trigram luoshu.Trigram
	}{
		{"ming_gua", mingGua}, {"door_gua", doorGua},
		{"master_gua", masterGua}, {"stove_gua", stoveGua},
	}
	nums := make([]int, len(inputs))
	for i, in := range inputs {
		num, err := luoshu.TrigramNumber(in.trigram)
		if err != nil {
			return LayoutResult{}, fmt.Errorf("invalid %s %q: %w", in.name, in.trigram, err)
		}
		nums[i] = num
	}
	mg := nums[0]
	mgGroup := LifeGroupEast
	if westGroup[mg] {
		mgGroup = LifeGroupWest
	}
	provenance, err := evidenceFacts("bazhai.east_west_groups", "bazhai.you_xing_patterns", "bazhai.you_xing_ratings", "bazhai.door_master_stove")
	if err != nil {
		return LayoutResult{}, err
	}
	return LayoutResult{
		Group:      mgGroup,
		MingGua:    string(mingGua),
		Door:       evalPosition(nums[1], mg),
		Master:     evalPosition(nums[2], mg),
		Stove:      evalPosition(nums[3], mg),
		Provenance: provenance,
	}, nil
}

func evalPosition(guaNum, mingGua int) DoorStoveInfo {
	group := TrigramGroupEast
	if westGroup[guaNum] {
		group = TrigramGroupWest
	}
	match := MatchBad
	if westGroup[guaNum] == westGroup[mingGua] {
		match = MatchLucky
	}
	youxing, rating := youxingForGua(mingGua, guaNum)
	return DoorStoveInfo{
		Direction: luoshu.PalaceAt(guaNum).Direction,
		GuaName:   luoshu.PalaceAt(guaNum).Name,
		Wuxing:    ganzhi.DecodeWuxing(luoshu.PalaceAt(guaNum).Element),
		YouXing:   youxing,
		Rating:    rating,
		GuaGroup:  group,
		Match:     match,
	}
}

func youxingForGua(mingGua, guaNum int) (YouXing, Rating) {
	p, ok := eightMansionPatterns[mingGua]
	if !ok {
		return "", ""
	}
	var youxing YouXing
	switch guaNum {
	case p.shengQi:
		youxing = YouXingShengQi
	case p.tianYi:
		youxing = YouXingTianYi
	case p.yanNian:
		youxing = YouXingYanNian
	case p.fuWei:
		youxing = YouXingFuWei
	case p.huoHai:
		youxing = YouXingHuoHai
	case p.wuGui:
		youxing = YouXingWuGui
	case p.liuSha:
		youxing = YouXingLiuSha
	case p.jueMing:
		youxing = YouXingJueMing
	default:
		return "", ""
	}
	return youxing, youxingRatings[youxing]
}
