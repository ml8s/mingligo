package ziwei

import "testing"

func blankPalaces() [12]Gong {
	var palaces [12]Gong
	for i := range palaces {
		palaces[i] = Gong{Index: GongIndex(i), Name: gongLabels[i]}
	}
	return palaces
}

func firstBrightZhi(star StarIndex) Zhi {
	for zhi := Zhi(1); zhi <= 12; zhi++ {
		if miaoWang(star, zhi) <= Wang {
			return zhi
		}
	}
	panic("no bright palace for star")
}

func TestFuXiangChaoyuanRequiresBothStars(t *testing.T) {
	palaces := blankPalaces()
	palaces[4].Stars = []StarInfo{makeStar(TianFu, "天府", "")}
	palaces[8].Stars = []StarInfo{makeStar(TianXiang, "天相", "")}
	if !hasPattern(findPatterns(palaces), "府相朝垣") {
		t.Error("府相朝垣 should match when 天府 and 天相 are present")
	}
}

func TestFuXiangChaoyuanOnlyFuShouldNotMatch(t *testing.T) {
	palaces := blankPalaces()
	palaces[4].Stars = []StarInfo{makeStar(TianFu, "天府", "")}
	if hasPattern(findPatterns(palaces), "府相朝垣") {
		t.Error("府相朝垣 should require both 天府 and 天相")
	}
}

func TestFuXiangChaoyuanOnlyXiangShouldNotMatch(t *testing.T) {
	palaces := blankPalaces()
	palaces[4].Stars = []StarInfo{makeStar(TianXiang, "天相", "")}
	if hasPattern(findPatterns(palaces), "府相朝垣") {
		t.Error("府相朝垣 should require both 天府 and 天相")
	}
}

func TestSunMoonBrightIncludesWealthAndTravelPalaces(t *testing.T) {
	palaces := blankPalaces()
	palaces[4].Zhi = firstBrightZhi(TaiYang)
	palaces[4].Stars = []StarInfo{makeStar(TaiYang, "太阳", "")}
	palaces[6].Zhi = firstBrightZhi(TaiYin)
	palaces[6].Stars = []StarInfo{makeStar(TaiYin, "太阴", "")}
	if !sunMoonBright(palaces) {
		t.Error("日月并明 should include bright sun and moon in wealth and travel palaces")
	}
}

func TestYueLangTianMenRequiresMoonAtHai(t *testing.T) {
	palaces := blankPalaces()
	palaces[0].Zhi = Zhi(12)
	palaces[0].Stars = []StarInfo{makeStar(TaiYin, "太阴", "")}
	if !hasPattern(findPatterns(palaces), "月朗天门") {
		t.Error("月朗天门 should match 太阴守亥命")
	}

	palaces[0].Zhi = Zhi(1)
	if hasPattern(findPatterns(palaces), "月朗天门") {
		t.Error("月朗天门 should require the command palace at 亥")
	}
}

func TestXingJiJiaYinSameSideShouldNotMatch(t *testing.T) {
	palaces := blankPalaces()
	palaces[3].Stars = []StarInfo{makeStar(TianXiang, "天相", "")}
	palaces[2].Stars = []StarInfo{makeStar(TianLiang, "天梁", "忌")}
	palaces[2].ZaYao = encodeShenShaList([]string{"天刑"})
	if hasPattern(findPatterns(palaces), "刑忌夹印") {
		t.Error("刑忌夹印 should require 化忌 and 天刑 on opposite sides")
	}
}

func TestJinCanGuangHuiRequiresSunInWuPalace(t *testing.T) {
	palaces := blankPalaces()
	palaces[0].Zhi = Zhi(7)
	palaces[0].Stars = []StarInfo{makeStar(TaiYang, "太阳", "")}
	if !hasPattern(findPatterns(palaces), "金灿光辉") {
		t.Error("金灿光辉 should match a sun alone in the ming palace at 午")
	}

	palaces[0].Zhi = Zhi(1)
	if hasPattern(findPatterns(palaces), "金灿光辉") {
		t.Error("金灿光辉 should require the ming palace at 午")
	}
}

func TestZiFuChaoyuanRequiresCommandLuAndPalace(t *testing.T) {
	palaces := blankPalaces()
	palaces[0].Zhi = Zhi(3)
	palaces[0].Stars = []StarInfo{makeStar(ZiWei, "紫微", "")}
	if hasPattern(findPatterns(palaces), "紫府朝垣") {
		t.Error("紫府朝垣 should require both 紫微 and 天府")
	}

	palaces[0].Stars = append(palaces[0].Stars, makeStar(TianFu, "天府", ""))
	palaces[4].Stars = []StarInfo{makeStar(ZuoFu, "左辅", "")}
	palaces[8].Stars = []StarInfo{makeStar(YouBi, "右弼", "")}
	if hasPattern(findPatterns(palaces), "紫府朝垣") {
		t.Error("紫府朝垣 requires active Lu, not merely ordinary auspicious stars")
	}

	palaces[4].Stars = []StarInfo{makeStar(LuCun, "禄存", "")}
	palaces[8].Stars = nil
	if !hasPattern(findPatterns(palaces), "紫府朝垣") {
		t.Error("紫府朝垣 should match 紫府守寅命 with 禄存 in the command triad")
	}

	palaces[0].Zhi = Zhi(4)
	if hasPattern(findPatterns(palaces), "紫府朝垣") {
		t.Error("紫府朝垣 should require the command palace at 寅 or 申")
	}
}

func TestFuXiangChaoyuanRequiresBothStarsOutsideCommand(t *testing.T) {
	palaces := blankPalaces()
	palaces[0].Stars = []StarInfo{makeStar(TianXiang, "天相", "")}
	palaces[4].Stars = []StarInfo{makeStar(TianFu, "天府", "")}
	if hasPattern(findPatterns(palaces), "府相朝垣") {
		t.Error("府相朝垣 should not count a star sitting in the command palace as flanking it")
	}
}

func TestKuiYueJiaMatchesReverseDirection(t *testing.T) {
	palaces := blankPalaces()
	palaces[1].Stars = []StarInfo{makeStar(TianYue, "天钺", "")}
	palaces[11].Stars = []StarInfo{makeStar(TianKui, "天魁", "")}
	if !hasPattern(findPatterns(palaces), "魁钺夹命") {
		t.Error("魁钺夹命 should match both directions")
	}
}

func TestZuoYouJiaMatchesReverseDirection(t *testing.T) {
	palaces := blankPalaces()
	palaces[1].Stars = []StarInfo{makeStar(YouBi, "右弼", "")}
	palaces[11].Stars = []StarInfo{makeStar(ZuoFu, "左辅", "")}
	if !hasPattern(findPatterns(palaces), "左右夹命") {
		t.Error("左右夹命 should match both directions")
	}
}

func TestFuBiGongZhuRequiresZiWeiOutsideCommand(t *testing.T) {
	palaces := blankPalaces()
	palaces[0].Stars = []StarInfo{makeStar(ZiWei, "紫微", "")}
	palaces[4].Stars = []StarInfo{makeStar(ZuoFu, "左辅", "")}
	palaces[8].Stars = []StarInfo{makeStar(YouBi, "右弼", "")}
	if !hasPattern(findPatterns(palaces), "辅弼拱主") {
		t.Error("辅弼拱主 should match two helpers in the command triad")
	}

	palaces[0].Stars = append(palaces[0].Stars,
		makeStar(ZuoFu, "左辅", ""), makeStar(YouBi, "右弼", ""))
	palaces[4].Stars = nil
	palaces[8].Stars = nil
	if hasPattern(findPatterns(palaces), "辅弼拱主") {
		t.Error("辅弼拱主 should not count helpers sitting with 紫微 as 拱照")
	}

	palaces[0].Stars = []StarInfo{makeStar(ZiWei, "紫微", "")}
	palaces[4].Stars = nil
	palaces[8].Stars = nil
	palaces[1].Stars = []StarInfo{makeStar(ZuoFu, "左辅", "")}
	palaces[11].Stars = []StarInfo{makeStar(YouBi, "右弼", "")}
	if !hasPattern(findPatterns(palaces), "辅弼拱主") {
		t.Error("辅弼拱主 should match reverse helpers flanking the command palace")
	}
}

func TestYangLiangChangLuAcceptsLuCun(t *testing.T) {
	palaces := blankPalaces()
	palaces[4].Stars = []StarInfo{
		makeStar(TaiYang, "太阳", ""),
		makeStar(TianLiang, "天梁", ""),
		makeStar(WenChang, "文昌", ""),
		makeStar(LuCun, "禄存", ""),
	}
	if !hasPattern(findPatterns(palaces), "阳梁昌禄") {
		t.Error("阳梁昌禄 should accept 禄存")
	}
}
