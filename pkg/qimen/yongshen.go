package qimen

import (
	"errors"
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// YongShenSymbol 表示一个奇门事象用神符号（门/星/神/干）。
type YongShenSymbol struct {
	Door   *DoorIndex   `json:"men,omitempty"`  // 事象门
	Star   *StarIndex   `json:"xing,omitempty"` // 事象星
	Spirit *SpiritIndex `json:"shen,omitempty"` // 事象神
	Gan    *ganzhi.Gan  `json:"gan,omitempty"`  // 事象干
}

// ErrInvalidYongShen marks malformed direct yong-shen combinations or birth
// facts before any board lookup is attempted.
var ErrInvalidYongShen = errors.New("invalid qimen yong-shen input")

func validateYongShenInput(symbols []YongShenSymbol, birthDate BirthDate) error {
	for i, symbol := range symbols {
		count := 0
		if symbol.Door != nil {
			if *symbol.Door < DoorXiu || *symbol.Door > DoorZhong {
				return fmt.Errorf("%w: symbol %d has invalid door %d", ErrInvalidYongShen, i+1, int(*symbol.Door))
			}
			count++
		}
		if symbol.Star != nil {
			if *symbol.Star < StarTianPeng || *symbol.Star > StarTianYing {
				return fmt.Errorf("%w: symbol %d has invalid star %d", ErrInvalidYongShen, i+1, int(*symbol.Star))
			}
			count++
		}
		if symbol.Spirit != nil {
			if *symbol.Spirit < SpiritZhiFu || *symbol.Spirit > SpiritTaiChang {
				return fmt.Errorf("%w: symbol %d has invalid spirit %d", ErrInvalidYongShen, i+1, int(*symbol.Spirit))
			}
			count++
		}
		if symbol.Gan != nil {
			if err := symbol.Gan.Validate(); err != nil {
				return fmt.Errorf("%w: symbol %d: %w", ErrInvalidYongShen, i+1, err)
			}
			count++
		}
		if count != 1 {
			return fmt.Errorf("%w: symbol %d must choose exactly one of door/star/spirit/gan", ErrInvalidYongShen, i+1)
		}
	}
	switch {
	case !birthDate.Has && birthDate.Time.IsZero():
	case birthDate.Has && birthDate.Precision == BirthDateMoment && !birthDate.Time.IsZero():
		if err := tianwen.CheckSupportedTime(birthDate.Time); err != nil {
			return fmt.Errorf("%w: birth time: %w", ErrInvalidYongShen, err)
		}
	default:
		return fmt.Errorf("%w: birth date requires Has=true, precision=moment, and a non-zero time", ErrInvalidYongShen)
	}
	return nil
}

// EncodeYongShen 解析单个用神符号（门/星/神/干名）。

// EncodeYongShen parses a yong-shen symbol from its Chinese name.
func EncodeYongShen(s string) (YongShenSymbol, error) {
	if d, ok := parseDoor(s); ok {
		return YongShenSymbol{Door: &d}, nil
	}
	if st, ok := parseStar(s); ok {
		return YongShenSymbol{Star: &st}, nil
	}
	if sp, ok := parseSpirit(s); ok {
		return YongShenSymbol{Spirit: &sp}, nil
	}
	if g, ok := parseGan(s); ok {
		if g == ganzhi.GanJia {
			return YongShenSymbol{}, fmt.Errorf("甲遁不露盘，不能作为独立用神；请传入日干/时干/年命或对应六仪")
		}
		return YongShenSymbol{Gan: &g}, nil
	}
	return YongShenSymbol{}, fmt.Errorf("未知用神符号 %q，可选：门、星、神、干；甲遁不露盘", s)
}

func parseDoor(s string) (DoorIndex, bool) {
	d, err := encodeDoorIndex(s)
	return d, err == nil
}

func parseStar(s string) (StarIndex, bool) {
	st, err := encodeStarIndex(s)
	return st, err == nil
}

func parseSpirit(s string) (SpiritIndex, bool) {
	sp, err := encodeSpiritIndex(s)
	return sp, err == nil
}

func parseGan(s string) (ganzhi.Gan, bool) {
	g, err := ganzhi.EncodeGan(s)
	return g, err == nil
}

// SymbolResult 单个用神符号的落宫状态。
type SymbolResult struct {
	Symbol         string       `json:"symbol"`
	Palace         GongIndex    `json:"gong"`
	TianGan        []ganzhi.Gan `json:"tian_gan"`
	KongWangBranch []ganzhi.Zhi `json:"kong_wang_zhi"`
	MaXingBranch   *ganzhi.Zhi  `json:"ma_xing_zhi,omitempty"`
}

// YongShenResult 奇门用神领域对象（用神符号组合落宫状态 + 年命干）。
// 奇门用神是问事符号体系，与八字用神候选（扶抑/调候）及格局证据（ge_ju）完全无关。
// 求测人定位（日干/时干落宫、生克）由排盘固有字段提供，见 Chart 顶层字段。
type YongShenResult struct {
	NianGanPalace  *GongIndex     `json:"nian_gan_gong,omitempty"` // 年命干落宫（需 birth_date；甲遁看六仪遁宫）
	NianGanLuoGong []GanGongLayer `json:"nian_gan_luo_gong,omitempty"`
	Symbols        []SymbolResult `json:"symbols"` // 用神符号组合落宫状态
}

// jiaDunLiuYi 甲遁：六甲 → 六仪（甲子遁戊/甲戌遁己/甲申遁庚/甲午遁辛/甲辰遁壬/甲寅遁癸）。
// 传入遁甲所依的地支（年支/日支/时支），返回对应的六仪。

func jiaDunLiuYi(zhi ganzhi.Zhi) (ganzhi.Gan, bool) {
	for i, z := range liuJiaZhi {
		if z == zhi {
			return liuJiaLiuYi[i], true
		}
	}
	return 0, false
}

// resolveJiaDunGan 若天干为甲，按所依地支（年/日/时支）遁入六仪。

func resolveJiaDunGan(gan ganzhi.Gan, zhi ganzhi.Zhi) ganzhi.Gan {
	if gan == ganzhi.GanJia {
		if liuYi, ok := jiaDunLiuYi(zhi); ok {
			return liuYi
		}
	}
	return gan
}

// resolveNianGan 出生年份 → 年命干落宫（甲年命遁六仪）。

func resolveNianGan(chart Chart, nian ganzhi.Zhu) *GongIndex {
	if nian.Gan == 0 {
		return nil
	}
	gan := resolveJiaDunGan(nian.Gan, nian.Zhi)
	palace := findGanPalaceIdx(chart.Board, gan)
	if palace > 0 {
		return &palace
	}
	return nil
}

func resolveNianGanLuoGong(chart Chart, nian ganzhi.Zhu) []GanGongLayer {
	if nian.Gan == 0 {
		return nil
	}
	return findGanGongLayers(chart.Board, resolveJiaDunGan(nian.Gan, nian.Zhi))
}

// symbolName 符号名称。

func symbolName(s YongShenSymbol, chart Chart) string {
	switch {
	case s.Door != nil:
		return decodeDoorIndex(*s.Door)
	case s.Star != nil:
		return decodeStarIndex(*s.Star)
	case s.Spirit != nil:
		return spiritDisplayName(*s.Spirit, chart.Board.YinDun, chart.Board.School)
	case s.Gan != nil:
		return ganzhi.GanName(*s.Gan)
	}
	return ""
}

// computeYongShenSymbols 聚合奇门用神（求测人 + 用神符号组合落宫）。

func computeYongShenSymbols(chart Chart, syms []YongShenSymbol) YongShenResult {
	return computeYongShen(chart, syms, BirthDate{}, false)
}

// computeYongShenWithBirth 聚合奇门用神，并按精确立春计算年命干落宫。

func computeYongShenWithBirth(chart Chart, syms []YongShenSymbol, birthDate BirthDate) YongShenResult {
	return computeYongShen(chart, syms, birthDate, true)
}

func computeYongShen(chart Chart, syms []YongShenSymbol, birthDate BirthDate, hasBirth bool) YongShenResult {
	ys := YongShenResult{Symbols: []SymbolResult{}}

	// 用神符号组合：逐个定位落宫取状态

	for _, s := range syms {
		sr := SymbolResult{
			Symbol: symbolName(s, chart), TianGan: []ganzhi.Gan{}, KongWangBranch: []ganzhi.Zhi{},
		}
		switch {
		case s.Door != nil:
			sr.Palace = findDoorPalaceIdx(chart.Board, *s.Door)
		case s.Star != nil:
			sr.Palace = findStarPalace(chart.Board, *s.Star)
		case s.Spirit != nil:
			sr.Palace = findSpiritPalaceIdx(chart.Board, *s.Spirit)
		case s.Gan != nil:
			sr.Palace = findGanPalaceIdx(chart.Board, *s.Gan)
		}
		if sr.Palace > 0 {
			for _, void := range chart.Board.KongWang {
				if void.Gong == sr.Palace {
					sr.KongWangBranch = append(sr.KongWangBranch, void.Branch)
				}
			}
			if chart.Board.MaXing.Gong == sr.Palace {
				branch := chart.Board.MaXing.Branch
				sr.MaXingBranch = &branch
			}
			if int(sr.Palace) >= 1 && int(sr.Palace) <= 9 {
				for _, item := range chart.Board.GongWei[sr.Palace-1].TianPan {
					sr.TianGan = append(sr.TianGan, item.Gan)
				}
				if pointer := chart.Board.GongWei[sr.Palace-1].TianPanGan; pointer != nil {
					sr.TianGan = append(sr.TianGan, *pointer)
				}
			}
		}
		ys.Symbols = append(ys.Symbols, sr)
	}

	// 年命干落宫（需出生年份；甲年命遁六仪）

	if hasBirth && birthDate.Has {
		nian := tianwen.NianZhu(time.Time(birthDate.Time))
		ys.NianGanPalace = resolveNianGan(chart, nian)
		ys.NianGanLuoGong = resolveNianGanLuoGong(chart, nian)
	}

	return ys
}

func findSpiritPalaceIdx(p Board, s SpiritIndex) GongIndex {
	for i, pg := range p.GongWei {
		if pg.Spirit == s {
			return GongIndex(i + 1)
		}
	}
	return 0
}
