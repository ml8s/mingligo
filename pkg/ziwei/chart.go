package ziwei

import (
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// computeChart builds the core ziwei chart (palaces + stars, no Brightness/patterns).
func computeChart(bz ganzhi.Bazi, lt tianwen.LunarTime) Chart {
	lunarMonth := publishedLunarMonth(lt)
	lunarDay := lt.Day
	shiZhi := bz.Shi.Zhi
	nianGan := bz.Nian.Gan
	nianZhi := bz.Nian.Zhi
	mingZhi, shenZhi := computeMingShen(lunarMonth, shiZhi)
	palaceZhis := arrangePalaceZhis(mingZhi)
	shenGong := findShenGongIndex(palaceZhis, shenZhi)
	mingGan, palaceGans := arrangePalaceGans(nianGan, mingZhi, (lunarMonth-int(shiZhi)+12)%12)
	ju := determineJuShu(mingGan, mingZhi)
	ziweiAnXingIdx := findZiwei(ju, lunarDay)
	tianfuAnXingIdx := (12 - ziweiAnXingIdx) % 12
	ziweiPos := anXingIdxToPalace(ziweiAnXingIdx, mingZhi)
	mainByPalace := placeMainStars(ziweiAnXingIdx, tianfuAnXingIdx, mingZhi)
	minorByPalace := placeMinorStars(ganzhi.Zhu{Gan: nianGan, Zhi: nianZhi}, lunarMonth, shiZhi, mingZhi)
	palaces := assemblePalaces(
		palaceZhis,
		palaceGans,
		shenGong,
		mainByPalace,
		minorByPalace,
	)
	return assembleCoreChart(
		palaces,
		coreCalendarFacts{
			ShenGong:        shenGong,
			JuShu:           ju,
			JuShuName:       juShuName(ju),
			ZiweiPos:        ziweiPos,
			NianGan:         nianGan,
			NianZhi:         nianZhi,
			ShiZhi:          shiZhi,
			LunarMonth:      lunarMonth,
			LunarDay:        lunarDay,
			BirthLunarMonth: lt.Month,
			BirthIsLeap:     lt.Leap,
		},
	)
}

// publishedLunarMonth keeps a leap month in its marked month for the first
// half and moves the second half to the following month.
func publishedLunarMonth(lt tianwen.LunarTime) int {
	if lt.Leap && lt.Day > 15 {
		return lt.Month + 1
	}
	return lt.Month
}

type coreCalendarFacts struct {
	JuShu           JuShu
	JuShuName       string
	ZiweiPos        GongIndex
	ShenGong        GongIndex
	NianGan         Gan
	NianZhi         Zhi
	ShiZhi          Zhi
	LunarMonth      int
	LunarDay        int
	BirthLunarMonth int
	BirthIsLeap     bool
}

func assemblePalaces(
	palaceZhis [12]Zhi,
	palaceGans [12]Gan,
	shenGong GongIndex,
	mainByPalace map[int][]StarIndex,
	minorByPalace map[int][]StarIndex,
) [12]Gong {
	var palaces [12]Gong
	for i := 0; i < 12; i++ {
		zhiIdx := zhiToZhiIdx(palaceZhis[i])
		major := mainByPalace[zhiIdx]
		minor := minorByPalace[zhiIdx]
		starInfos := make([]StarInfo, 0, len(major)+len(minor))
		for _, star := range major {
			starInfos = append(starInfos, newStarInfo(star, true))
		}
		for _, star := range minor {
			starInfos = append(starInfos, newStarInfo(star, false))
		}
		palaces[i] = Gong{
			Index:        GongIndex(i),
			Name:         gongLabels[i],
			Gan:          palaceGans[i],
			Zhi:          palaceZhis[i],
			IsBodyPalace: GongIndex(i) == shenGong,
			Stars:        starInfos,
		}
	}
	return palaces
}

func assembleCoreChart(palaces [12]Gong, facts coreCalendarFacts) Chart {
	return Chart{
		GongWei:         palaces,
		MingGong:        0,
		ShenGong:        facts.ShenGong,
		JuShu:           facts.JuShu,
		JuShuName:       facts.JuShuName,
		ZiweiPos:        facts.ZiweiPos,
		NianGan:         facts.NianGan,
		NianZhi:         facts.NianZhi,
		ShiZhi:          facts.ShiZhi,
		LunarMonth:      facts.LunarMonth,
		LunarDay:        facts.LunarDay,
		BirthLunarMonth: facts.BirthLunarMonth,
		BirthIsLeap:     facts.BirthIsLeap,
	}
}

// sanFangSiZheng returns the palace relation only. Star facts remain owned by
// each palace in ShiErGong.
func sanFangSiZheng(palaces [4]GongIndex) SanFangSiZheng {
	return SanFangSiZheng{MingGong: palaces[:]}
}

// buildChartDetail enriches a core chart with siHua, Brightness, and patterns.
func buildChartDetail(chart Chart) Chart {
	chart = applyBrightnessAndSiHua(chart)
	chart.SiHua = computeSiHua(chart.NianGan)
	chart.KongGong = computeKongGong(chart.GongWei)
	chart.Patterns = findPatterns(chart.GongWei)
	chart.SanFangSiZheng = sanFangSiZheng(sanFang(0))
	return markYuanGong(chart)
}

func applyBrightnessAndSiHua(chart Chart) Chart {
	siHua := computeSiHua(chart.NianGan)
	for i := range chart.GongWei {
		stars := make([]StarInfo, 0, len(chart.GongWei[i].Stars))
		for _, star := range chart.GongWei[i].Stars {
			if star.IsMajor || star.Star == WenChang || star.Star == WenQu {
				brightness := miaoWang(star.Star, chart.GongWei[i].Zhi)
				star.Brightness = &brightness
				star.BrightnessGroup = brightnessGroupOf(brightness)
			}
			if transformation, ok := siHua[star.Star]; ok {
				star.SiHua = transformation
			}
			stars = append(stars, star)
		}
		chart.GongWei[i].Stars = stars
		majorCount := 0
		for _, star := range stars {
			if star.IsMajor {
				majorCount++
			}
		}
		switch majorCount {
		case 0:
			chart.GongWei[i].MajorStarState = majorStarNone
		case 1:
			chart.GongWei[i].MajorStarState = majorStarSingle
		default:
			chart.GongWei[i].MajorStarState = majorStarMulti
		}
	}
	return chart
}

func markYuanGong(chart Chart) Chart {
	yuanGongIdx := yuanGongPalace(chart.GongWei, chart.NianGan)
	chart.GongWei[yuanGongIdx].IsYuanGong = true
	return chart
}

// computeKongGong 找出所有无主星宫位，借对宫主星（紫微空宫借星——确定性派生）。
func computeKongGong(gongWei [12]Gong) []KongGongInfo {
	var out []KongGongInfo
	for i := range gongWei {
		if hasMajorStar(gongWei[i]) {
			continue
		}
		dui := (i + 6) % 12
		out = append(out, KongGongInfo{KongGong: GongIndex(i), JieGong: GongIndex(dui)})
	}
	return out
}

func hasMajorStar(g Gong) bool {
	for _, s := range g.Stars {
		if s.IsMajor {
			return true
		}
	}
	return false
}
