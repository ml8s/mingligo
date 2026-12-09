package ziwei

import (
	"sort"
)

// ── 坐标系统一辅助层 ──────────────────────────────────────────────
// 内部坐标约定（全部领域根表达）：
//   zhiIdx (int)      : 地支索引，0=子 1=丑 ... 11=亥 —— 地支历法根，安星最终落在此
//   anXingIdx (int)   : 安星索引，0=寅 1=卯 ... 11=丑 —— 紫微「定寅首」安星坐标系
//   GongIndex       : 命宫序，0=命宫 ... 11=父母 —— 仅用于输出层
// 安星/流盘内部计算统一用 zhiIdx；GongIndex 只在 Chart.GongWei 输出时生成。
// 转换关系：
//   zhiIdx → Zhi        : +1
//   Zhi → zhiIdx        : -1
//   anXingIdx → zhiIdx  : (anXingIdx + 2) % 12   （寅=0 → 子=2）
//   zhiIdx → anXingIdx  : (zhiIdx - 2 + 12) % 12
//   zhiIdx → GongIndex（命宫支锚定）: 见 palace_map.go zhiIdxToPalaceIndex

// zhiIdxToZhi converts earth zhi index (0=子) to Zhi (1-12).

func zhiIdxToZhi(zhiIdx int) Zhi {
	return Zhi((zhiIdx%12+12)%12 + 1)
}

// zhiToZhiIdx converts Zhi (1-12) to earth zhi index (0=子).

func zhiToZhiIdx(z Zhi) int {
	return (int(z) - 1 + 12) % 12
}

// anXingIdxToZhiIdx converts 安星索引 (寅=0 安星序) to 地支索引 (子=0).

func anXingIdxToZhiIdx(anXingIdx int) int {
	return (2 + anXingIdx) % 12
}

// zhiIdxToAnXingIdx converts 地支索引 (子=0) to 安星索引 (寅=0 安星序).

func zhiIdxToAnXingIdx(zhiIdx int) int {
	return ((zhiIdx-2)%12 + 12) % 12
}

// FlowPalace is one gong of a flow chart (流年/流月/流日/流时盘),
// expressed in earth-zhi coordinates.
type FlowPalace struct {
	Zhi    Zhi        `json:"zhi"`         // 地支
	Gan    Gan        `json:"gan"`         // 宫干（五虎遁，流期干遁出）
	Name   string     `json:"name"`        // 宫名（命盘标签）
	Stars  []FlowStar `json:"xing"`        // 流曜星名（无则为空）
	IsMing bool       `json:"is_liu_ming"` // 是否流盘命宫
}

// buildFlowPalaces builds a 12-gong flow chart in 安星序 (寅=0 ... 丑=11).
// 真相源：宫名 = 地支 → GongIndex → 标签，顺逆由公式表达，不存宫名顺序数组。
// liuPanIdx 是流盘索引（流年/月/日/时），用于确定流盘命宫（IsMing 标记）。
// liuPanIdx 是流盘起点（安星索引），用于宫名推导。

func buildFlowPalaces(liuPanIdx int, flowGan Gan, starByAnXingIdx map[int][]FlowStar) [12]FlowPalace {
	var out [12]FlowPalace
	for i := 0; i < 12; i++ {
		zhiIdx := anXingIdxToZhiIdx(i)
		// 流盘宫名 = gongLabels（根）的反向索引（顺时针序）：
		//   流盘序 names[i] = PALACES[(i - liuPanIdx) % 12]

		palIdx := ((i-liuPanIdx)%12 + 12) % 12
		name := gongLabels[(12-palIdx)%12]
		stars := starByAnXingIdx[i]
		if stars == nil {
			stars = []FlowStar{}
		}
		stars = sortFlowStars(stars)
		out[i] = FlowPalace{
			Zhi:    zhiIdxToZhi(zhiIdx),
			Gan:    flowPalaceGan(flowGan, i),
			Name:   name,
			Stars:  stars,
			IsMing: palIdx == int(gongMing),
		}
	}
	return out
}

// FlowTransformation is one complete flow-period transformation: the
// transformed natal star, its Hua, and the natal palace where it lands.
type FlowTransformation struct {
	Star   StarIndex `json:"xing"`
	Hua    SiHua     `json:"hua"`
	Palace GongIndex `json:"gong"`
}

// newFlowTransformations projects the transformation links into a stable,
// palace-resolved fact list. It never emits two maps for one fact.

func newFlowTransformations(
	transformations siHuaResult, palaces []SiHuaPalaceLink,
) []FlowTransformation {
	result := make([]FlowTransformation, 0, len(transformations))
	for star, hua := range transformations {
		result = append(result, FlowTransformation{
			Star: star, Hua: hua, Palace: siHuaPalaceValue(palaces, star),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return starName(result[i].Star) < starName(result[j].Star)
	})
	return result
}

func siHuaPalaceValue(links []SiHuaPalaceLink, star StarIndex) GongIndex {
	palace, _ := siHuaPalaceIndex(links, star)
	return palace
}

// flowStarKindOf extracts the FlowStarKind from a period-prefixed display name.

func flowStarKindOf(name string) FlowStarKind {
	runes := []rune(name)
	var k rune
	if len(runes) < 2 {
		if len(runes) == 0 {
			return fskNone
		}
		k = runes[0]
	} else {
		k = runes[1]
	}
	parsed, _ := encodeFlowStarKind(string(k))
	return parsed
}

// flowStarList builds FlowStar values from display names (test/helper use).
// sortFlowStars gives the JSON contract a deterministic array order. The order
// follows the conventional flow-star enumeration (禄羊陀魁钺马鸾喜昌曲), not a
// new fortune ranking.

func sortFlowStars(stars []FlowStar) []FlowStar {
	ordered := make([]FlowStar, 0, len(stars))
	ordered = append(ordered, stars...)
	sort.SliceStable(ordered, func(i, j int) bool {
		li, lj := flowStarDisplayRank[ordered[i].Kind], flowStarDisplayRank[ordered[j].Kind]
		if li != lj {
			return li < lj
		}
		return ordered[i].Name < ordered[j].Name
	})
	return ordered
}

var flowStarDisplayRank = map[FlowStarKind]int{
	fskLu: 0, fskYang: 1, fskTuo: 2, fskKui: 3, fskYue: 4,
	fskMa: 5, fskLuan: 6, fskXi: 7, fskChang: 8, fskQu: 9,
}
