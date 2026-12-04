package qimen

import (
	"sort"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// SpecializedContext holds engine-owned facts for specialized readings.
// Python may add fixed palace presentation metadata, but never reselect facts.
type SpecializedContext struct {
	GengGe      []GengGeFact      `json:"geng_ge"`
	LostContext []LostContextFact `json:"lost_facts"`
	Thief       []ThiefFact       `json:"thief_facts"`
	Tianwang    []TianwangFact    `json:"tianwang_facts"`
}

// GengGeFact is one 击刑/入墓/庚格 finding at a pillar level.
type GengGeFact struct {
	Level    PillarLevel `json:"level"`
	Gong     GongIndex   `json:"gong"`
	Door     string      `json:"men,omitempty"`
	EarthGan ganzhi.Gan  `json:"earth_gan"`
}

// LostContextFact is one 失物 context fact (where/how the lost thing lies).
type LostContextFact struct {
	Gong      GongIndex `json:"gong"`
	Door      string    `json:"men,omitempty"`
	WangShuai string    `json:"wang_shuai,omitempty"`
}

// ThiefFact is one 六贼 context fact for a lost-things reading.
type ThiefFact struct {
	Role              string    `json:"role"`
	Symbol            string    `json:"symbol"`
	Gong              GongIndex `json:"gong"`
	WangShuaiLabel    string    `json:"wang_shuai"`
	LuckyPatternNames []string  `json:"lucky_ge_ju_names"`
}

// TianwangFact is one 天网四张 context fact.
type TianwangFact struct {
	Kind           string          `json:"kind"`
	Gan            ganzhi.Gan      `json:"gan"`
	Gong           GongIndex       `json:"gong"`
	HourGong       GongIndex       `json:"hour_gong"`
	RelationToHour ElementRelation `json:"relation_to_hour"`
}

type pillarLevel struct {
	Level PillarLevel
	Gan   ganzhi.Gan
	Zhi   ganzhi.Zhi
}

func computeSpecializedContext(chart Chart, bz ganzhi.Bazi) SpecializedContext {
	return SpecializedContext{
		GengGe:      computeGengGeFacts(chart, bz),
		LostContext: computeLostContextFacts(chart),
		Thief:       computeThiefFacts(chart),
		Tianwang:    computeTianwangFacts(chart),
	}
}

func computeGengGeFacts(chart Chart, bz ganzhi.Bazi) []GengGeFact {
	pillars := []pillarLevel{
		{Level: levelYear, Gan: bz.Nian.Gan, Zhi: bz.Nian.Zhi},
		{Level: levelMonth, Gan: bz.Yue.Gan, Zhi: bz.Yue.Zhi},
		{Level: levelDay, Gan: bz.Ri.Gan, Zhi: bz.Ri.Zhi},
		{Level: levelHour, Gan: bz.Shi.Gan, Zhi: bz.Shi.Zhi},
	}
	result := []GengGeFact{}
	for _, interaction := range chart.GanInteractions {
		if interaction.TianPanGan != ganzhi.GanGeng {
			continue
		}
		for _, pillar := range pillars {
			target := resolveJiaDunGan(pillar.Gan, pillar.Zhi)
			if interaction.DiPanGan != target {
				continue
			}
			door := ""
			if int(interaction.Gong) >= 1 && int(interaction.Gong) <= len(chart.Board.GongWei) {
				palace := chart.Board.GongWei[int(interaction.Gong)-1]
				if palace.DoorSet && palace.Door != 0 {
					door = decodeDoorIndex(palace.Door)
				}
			}
			result = append(result, GengGeFact{
				Level: pillar.Level, Gong: interaction.Gong, Door: door,
				EarthGan: interaction.DiPanGan,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		left, right := levelRank(result[i].Level), levelRank(result[j].Level)
		if left != right {
			return left < right
		}
		return result[i].Gong < result[j].Gong
	})
	return result
}

const qimenLevelCount = 4

func levelRank(level PillarLevel) int {
	switch level {
	case levelYear:
		return 0
	case levelMonth:
		return 1
	case levelDay:
		return 2
	case levelHour:
		return 3
	default:
		return qimenLevelCount
	}
}

func computeLostContextFacts(chart Chart) []LostContextFact {
	if chart.HourStemPalace.Palace == 0 {
		return []LostContextFact{}
	}
	palace := chart.HourStemPalace.Palace
	door := ""
	if int(palace) >= 1 && int(palace) <= len(chart.Board.GongWei) {
		item := chart.Board.GongWei[int(palace)-1]
		if item.DoorSet && item.Door != 0 {
			door = decodeDoorIndex(item.Door)
		}
	}
	return []LostContextFact{{
		Gong: palace, Door: door,
		WangShuai: ganzhi.DecodeWangShuai(chart.HourStemPalace.WangShuai.WangShuai),
	}}
}

func luckyPatternsAt(patterns []Pattern, gong GongIndex) []string {
	names := []string{}
	for _, pattern := range patterns {
		if !pattern.Auspicious {
			continue
		}
		for _, palace := range pattern.GongWei {
			if palace == gong {
				names = append(names, pattern.Name)
				break
			}
		}
	}
	return names
}

func computeThiefFacts(chart Chart) []ThiefFact {
	starLabels := map[GongIndex]string{}
	for _, row := range chart.XingGongWuXing {
		if row.Star == StarTianPeng {
			starLabels[row.Gong] = row.TraditionalLabel
		}
	}
	palaceWang := map[GongIndex]string{}
	for _, row := range chart.GongWangShuai {
		palaceWang[row.Gong] = ganzhi.DecodeWangShuai(row.WangShuai)
	}

	result := []ThiefFact{}
	add := func(role, symbol string, gong GongIndex, label string) {
		lucky := luckyPatternsAt(chart.Patterns, gong)
		if lucky == nil {
			lucky = []string{}
		}
		result = append(result, ThiefFact{
			Role: role, Symbol: symbol, Gong: gong,
			WangShuaiLabel: label, LuckyPatternNames: lucky,
		})
	}

	for index, palace := range chart.Board.GongWei {
		gong := GongIndex(index + 1)
		if gong == GongZhong {
			continue
		}
		hasPeng := false
		for _, symbol := range palace.TianPan {
			if symbol.Star == StarTianPeng {
				hasPeng = true
				break
			}
		}
		if hasPeng {
			label := starLabels[gong]
			if label == "" {
				label = "未知"
			}
			add("大贼", "天蓬", gong, label)
		}
		if palace.SpiritSet && spiritIsYinXuanWu(palace.Spirit, chart.Board.YinDun, chart.Board.School) {
			label := palaceWang[gong]
			if label == "" {
				label = "未知"
			}
			add("小贼", "玄武", gong, label)
		}
	}
	return result
}

func computeTianwangFacts(chart Chart) []TianwangFact {
	hourGong := chart.HourStemPalace.Palace
	if hourGong == 0 {
		return []TianwangFact{}
	}
	result := []TianwangFact{}
	for _, interaction := range chart.GanInteractions {
		if interaction.Gong != hourGong {
			continue
		}
		kind := ""
		switch interaction.TianPanGan {
		case ganzhi.GanGui:
			kind = "天网四张"
		case ganzhi.GanRen:
			kind = "地罗遮蔽"
		default:
			continue
		}
		result = append(result, TianwangFact{
			Kind: kind, Gan: interaction.TianPanGan,
			Gong: interaction.Gong, HourGong: hourGong,
			RelationToHour: elementRelation(
				palaceWuxing(interaction.Gong), palaceWuxing(hourGong),
			),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Gong < result[j].Gong
	})
	return result
}

func elementRelation(source, target ganzhi.Wuxing) ElementRelation {
	if source == target {
		return elementSame
	}
	switch {
	case ganzhi.Sheng(source, target):
		return elementGenerates
	case ganzhi.Ke(source, target):
		return elementControls
	case ganzhi.Sheng(target, source):
		return elementGeneratedBy
	default:
		return elementControlledBy
	}
}
