package ziwei

import "github.com/ml8s/mingligo/pkg/ganzhi"

// This file implements the 紫微合盘 (cross-chart bond) in four orthogonal
// layers that mirror the practitioner's reading workflow:
//
//	Layer 1  BondPalace    — atomic palace reading (self-contained)
//	Layer 2  BondPalacePair — same-label palace pair + structural relation
//	Layer 3  BondCrossSiHua — directional year-stem transformation landing
//	Layer 4  Bond          — six palace pairs + cross sihua set
//
// Each layer depends only on the layers below it.

// bondPalaceIndices are the six relationship-critical palaces in reading
// order: 命宫(0), 夫妻宫(2), 子女宫(3), 财帛宫(4), 福德宫(10), 官禄宫(8).
var bondPalaceIndices = [6]GongIndex{0, 2, 3, 4, 10, 8}

// BondStar is one star's complete observable state. Brightness, SiHua, and
// the major/minor split are independent dimensions — changing one does not
// affect the others.
type BondStar struct {
	Name            string `json:"ming" jsonschema:"星名。"`
	IsMajor         bool   `json:"zhu_xing" jsonschema:"是否主星。"`
	Brightness      string `json:"liang_du,omitempty" jsonschema:"亮度：庙/旺/得/利/平/陷/不。主星和文昌文曲有值。"`
	BrightnessGroup string `json:"liang_du_group,omitempty" jsonschema:"亮度分组：庙旺/落陷/平。"`
	SiHua           string `json:"si_hua,omitempty" jsonschema:"四化：禄/权/科/忌。空表示无化。"`
}

// BondPalace is one palace's complete reading. Self-contained: it does not
// reference the other chart in any way.
type BondPalace struct {
	Label      string     `json:"gong_ming" jsonschema:"宫名。"`
	Zhi        string     `json:"zhi" jsonschema:"宫位地支。"`
	Gan        string     `json:"gan" jsonschema:"宫干。"`
	Stars      []BondStar `json:"xing_yao" jsonschema:"宫内星曜，含主星和辅星。"`
	MajorState string     `json:"zhu_xing_state" jsonschema:"主星配置：无主星/唯一主星/多主星。"`
	IsBody     bool       `json:"shen_gong,omitempty" jsonschema:"是否身宫落此宫。"`
}

// BondPalaceRelation is the structural-geometric relation between the same
// palace label in two charts, determined by the distance between the two
// palace branches. It is a pure coordinate fact, not a judgment.
type BondPalaceRelation string

// BondSameGong..BondYiWei enumerate the structural palace-pair relations.
const (
	BondSameGong BondPalaceRelation = "同宫" // same branch
	BondDuiChong BondPalaceRelation = "对冲" // 6 apart (opposition)
	BondSanHe    BondPalaceRelation = "三合" // 4 or 8 apart (trine)
	BondYiWei    BondPalaceRelation = "异位" // any other distance
)

// BondPalacePair holds the same palace from both charts plus the structural
// relation and the derived status.
type BondPalacePair struct {
	A        BondPalace         `json:"a" jsonschema:"甲方此宫读数。"`
	B        BondPalace         `json:"b" jsonschema:"乙方此宫读数。"`
	Relation BondPalaceRelation `json:"guan_xi" jsonschema:"宫支结构关系：同宫/对冲/三合/异位。"`
	Status   string             `json:"status" jsonschema:"派生判读。"`
}

// BondCrossSiHua records one directional year-stem transformation landing:
// whose year stem (From), which transformation (Hua), which star is
// transformed (Star), and which palace in the other chart it lands in
// (ToLabel). Direction is determined by From — it is never symmetric.
type BondCrossSiHua struct {
	From         string `json:"cong" jsonschema:"来源方：a 或 b。"`
	Hua          string `json:"hua" jsonschema:"四化类型：禄/权/科/忌。"`
	Star         string `json:"xing" jsonschema:"被化的星名。"`
	ToLabel      string `json:"ru_gong" jsonschema:"落入对方宫名。"`
	ToZhi        string `json:"ru_zhi" jsonschema:"落入对方宫支。"`
	ToBrightness string `json:"ru_liang_du,omitempty" jsonschema:"落点亮度（主星）。"`
}

// Bond is the complete cross-chart bond output, organized by domain layer.
type Bond struct {
	// Layer 2: six palace pairs in reading order.
	MingGong   BondPalacePair `json:"ming_gong" jsonschema:"双方命宫。"`
	FuQiGong   BondPalacePair `json:"fu_qi_gong" jsonschema:"双方夫妻宫。"`
	ZiNvGong   BondPalacePair `json:"zi_nv_gong" jsonschema:"双方子女宫。"`
	CaiBoGong  BondPalacePair `json:"cai_bo_gong" jsonschema:"双方财帛宫。"`
	FuDeGong   BondPalacePair `json:"fu_de_gong" jsonschema:"双方福德宫。"`
	GuanLuGong BondPalacePair `json:"guan_lu_gong" jsonschema:"双方官禄宫。"`

	// Layer 3: cross-chart SiHua projections (directional, asymmetric).
	CrossSiHua []BondCrossSiHua `json:"jiao_hu_si_hua" jsonschema:"交叉四化列表。"`
}

// BondSideFacts carries the complete natal palace readings consumed by bond.
// Extracted from a Chart; one instance per side.
type BondSideFacts struct {
	Palaces [12]BondPalace `json:"-"` // all twelve palaces (indexed by GongIndex)
	NianGan Gan            `json:"-"` // year stem (for cross-sihua)
}

// BondSideFacts extracts the complete palace readings from a chart for bond
// computation.
func (c Chart) BondSideFacts() BondSideFacts {
	var facts BondSideFacts
	facts.NianGan = c.NianGan
	for i := range c.GongWei {
		g := c.GongWei[i]
		stars := make([]BondStar, 0, len(g.Stars))
		for _, s := range g.Stars {
			bs := BondStar{
				Name:    s.Name,
				IsMajor: s.IsMajor,
			}
			if s.BrightnessGroup != "" {
				bs.BrightnessGroup = string(s.BrightnessGroup)
			}
			// Brightness 的零值是庙（Miao=0）：未计算亮度的辅星上它没有
			// 意义。真实亮度只伴随 BrightnessGroup 出现（主星与文昌/文曲）。
			if s.BrightnessGroup != "" {
				bs.Brightness = decodeBrightness(*s.Brightness)
			}
			if s.SiHua != "" {
				bs.SiHua = string(s.SiHua)
			}
			stars = append(stars, bs)
		}
		facts.Palaces[i] = BondPalace{
			Label:      g.Name,
			Zhi:        ganzhiDecodeZhi(g.Zhi),
			Gan:        ganzhiDecodeGan(g.Gan),
			Stars:      stars,
			MajorState: string(g.MajorStarState),
			IsBody:     g.IsBodyPalace,
		}
	}
	return facts
}

// ComputeBond returns the full cross-chart bond from two complete side
// facts. It computes Layer 2 (palace pairs with structural relation and
// derived status) and Layer 3 (directional cross-sihua projections).
func ComputeBond(a, b BondSideFacts) Bond {
	pairs := bondPalacePairs(a, b)
	cross := bondCrossSiHua(a, b)
	return Bond{
		MingGong:   pairs[0],
		FuQiGong:   pairs[1],
		ZiNvGong:   pairs[2],
		CaiBoGong:  pairs[3],
		FuDeGong:   pairs[4],
		GuanLuGong: pairs[5],
		CrossSiHua: cross,
	}
}

func bondPalacePairs(a, b BondSideFacts) [6]BondPalacePair {
	var pairs [6]BondPalacePair
	for i, idx := range bondPalaceIndices {
		aP := a.Palaces[idx]
		bP := b.Palaces[idx]
		pairs[i] = BondPalacePair{
			A:        aP,
			B:        bP,
			Relation: palaceRelation(aP.Zhi, bP.Zhi),
			Status:   pairStatus(idx, &aP, &bP),
		}
	}
	return pairs
}

// palaceRelation derives the structural relation from the two palace branches.
func palaceRelation(aZhi, bZhi string) BondPalaceRelation {
	ai := ganzhiZhiIndex(aZhi)
	bi := ganzhiZhiIndex(bZhi)
	if ai < 0 || bi < 0 {
		return BondYiWei
	}
	diff := (bi - ai + 12) % 12
	switch diff {
	case 0:
		return BondSameGong
	case 6:
		return BondDuiChong
	case 4, 8:
		return BondSanHe
	default:
		return BondYiWei
	}
}

// bondCrossSiHua computes directional cross-chart SiHua: where A's year-stem
// transformations land in B's chart, and vice versa.
func bondCrossSiHua(a, b BondSideFacts) []BondCrossSiHua {
	var out []BondCrossSiHua
	out = append(out, crossSiHuaDirection("a", a.NianGan, b)...)
	out = append(out, crossSiHuaDirection("b", b.NianGan, a)...)
	return out
}

func crossSiHuaDirection(from string, nianGan Gan, target BondSideFacts) []BondCrossSiHua {
	stars, ok := siHuaTable[nianGan]
	if !ok {
		return nil
	}
	huas := [4]SiHua{HuaLu, HuaQuan, HuaKe, HuaJi}
	var out []BondCrossSiHua
	for i, star := range stars {
		entry := BondCrossSiHua{
			From: from,
			Hua:  string(huas[i]),
			Star: starName(star),
		}
		for pi := range target.Palaces {
			for _, s := range target.Palaces[pi].Stars {
				if s.Name == entry.Star {
					entry.ToLabel = target.Palaces[pi].Label
					entry.ToZhi = target.Palaces[pi].Zhi
					entry.ToBrightness = s.Brightness
					break
				}
			}
			if entry.ToLabel != "" {
				break
			}
		}
		out = append(out, entry)
	}
	return out
}

func pairStatus(palace GongIndex, aPalace, bPalace *BondPalace) string {
	switch palace {
	case gongMing:
		return mingStatus(aPalace, bPalace)
	case gongFuQi:
		return spouseStatus(aPalace, bPalace)
	case gongZiNv:
		return childStatus(aPalace, bPalace)
	case gongCaiBo:
		return wealthStatus(aPalace, bPalace)
	case gongFuDe:
		return fortuneStatus(aPalace, bPalace)
	case gongGuanLu:
		return careerStatus(aPalace, bPalace)
	}
	return ""
}

func mingStatus(a, b *BondPalace) string {
	return starPresence(a, b, "命宫")
}

func spouseStatus(a, b *BondPalace) string {
	return starPresence(a, b, "夫妻宫")
}

func childStatus(a, b *BondPalace) string {
	return starPresence(a, b, "子女宫")
}

func wealthStatus(a, b *BondPalace) string {
	return starPresence(a, b, "财帛宫")
}

func fortuneStatus(a, b *BondPalace) string {
	return starPresence(a, b, "福德宫")
}

func careerStatus(a, b *BondPalace) string {
	return starPresence(a, b, "官禄宫")
}

func starPresence(a, b *BondPalace, label string) string {
	aHas := a.MajorState != string(majorStarNone)
	bHas := b.MajorState != string(majorStarNone)
	switch {
	case !aHas && !bHas:
		return "双方" + label + "皆无主星，按紫微通例借对宫主星观察"
	case !bHas:
		return "A方" + label + "有主星，B方" + label + "无主星，按通例借对宫"
	case !aHas:
		return "A方" + label + "无主星，按通例借对宫；B方" + label + "有主星"
	default:
		return "双方" + label + "皆有主星"
	}
}

// gongCaiBo, gongFuDe, gongGuanLu are aliases for the three additional
// palaces used by bond. They map to the gongLabels indices.
const (
	gongCaiBo  GongIndex = 4  // 财帛
	gongFuDe   GongIndex = 10 // 福德
	gongGuanLu GongIndex = 8  // 官禄
)

// ganzhiDecodeZhi decodes a Zhi to its display text.
func ganzhiDecodeZhi(z Zhi) string { return ganzhi.DecodeZhi(z) }

// ganzhiDecodeGan decodes a Gan to its display text.
func ganzhiDecodeGan(g Gan) string { return ganzhi.DecodeGan(g) }

// ganzhiZhiIndex returns the 0-based index of a zhi display string.
func ganzhiZhiIndex(s string) int {
	z, err := ganzhi.EncodeZhi(s)
	if err != nil {
		return -1
	}
	return int(z) - 1
}
