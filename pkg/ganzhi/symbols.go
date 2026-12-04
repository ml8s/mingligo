package ganzhi

import (
	"encoding/json"
	"fmt"
)

// -- Symbol → Text -----------------------------------------------------------

// GanName returns the Chinese character for a heavenly gan (e.g. "甲").

// DecodeGan returns the Chinese name of a heavenly stem.
func DecodeGan(g Gan) string { return ganNames[g] }

func (g Gan) String() string { return DecodeGan(g) }

// GanName returns the Chinese name of a heavenly stem.
func GanName(g Gan) string { return DecodeGan(g) }

// ZhiName returns the Chinese character for an earthly zhi (e.g. "子").

// DecodeZhi returns the Chinese name of an earthly branch.
func DecodeZhi(z Zhi) string { return zhiNames[z] }

func (z Zhi) String() string { return DecodeZhi(z) }

// ZhiName returns the Chinese name of an earthly branch.
func ZhiName(z Zhi) string { return DecodeZhi(z) }

// ZhiAnimal returns the zodiac animal for an earthly zhi (e.g. "鼠" for 子).

// ZhiAnimal returns the zodiac animal for an earthly branch.
func ZhiAnimal(z Zhi) string { return zhiAnimals[z] }

func (w Wuxing) String() string { return DecodeWuxing(w) }

// DecodeWuxing returns the Chinese name of a 五行 element.
func DecodeWuxing(w Wuxing) string {
	switch w {
	case WxMu:
		return "木"
	case WxHuo:
		return "火"
	case WxTu:
		return "土"
	case WxJin:
		return "金"
	case WxShui:
		return "水"
	}
	return "未知"
}

func (g Gender) String() string { return string(g) }

// -- Text → Symbol -----------------------------------------------------------

// EncodeGan converts a Chinese gan name (e.g. "甲") to a Gan value.

// EncodeGan parses a heavenly stem from its Chinese name.
func EncodeGan(s string) (Gan, error) {
	for i := 1; i <= 10; i++ {
		if ganNames[i] == s {
			return Gan(i), nil
		}
	}
	return 0, fmt.Errorf("unknown gan: %q", s)
}

// EncodeZhi converts a Chinese zhi name (e.g. "子") to a Zhi value.

// EncodeZhi parses an earthly branch from its Chinese name.
func EncodeZhi(s string) (Zhi, error) {
	for i := 1; i <= 12; i++ {
		if zhiNames[i] == s {
			return Zhi(i), nil
		}
	}
	return 0, fmt.Errorf("unknown zhi: %q", s)
}

// EncodeWuxing converts a Chinese or English element name to a Wuxing value.

// EncodeWuxing parses a 五行 element from its Chinese name.
func EncodeWuxing(s string) (Wuxing, error) {
	switch s {
	case "木", "wood":
		return WxMu, nil
	case "火", "fire":
		return WxHuo, nil
	case "土", "earth":
		return WxTu, nil
	case "金", "metal":
		return WxJin, nil
	case "水", "water":
		return WxShui, nil
	}
	return 0, fmt.Errorf("unknown wuxing: %q", s)
}

// EncodeGender converts a string to a Gender value.

func EncodeGender(s string) (Gender, error) {
	switch s {
	case "male", "男":
		return Male, nil
	case "female", "女":
		return Female, nil
	}
	return "", fmt.Errorf("unknown gender: %q", s)
}

// -- WangShuai (五行旺衰) ------------------------------------------------------

// WangShuai classifies the five-phase prosperity state.

type WangShuai int

const WSNone WangShuai = -1 // 空/未聚合

const (
	WSWang  WangShuai = iota // 旺
	WSXiang                  // 相
	WSXiu                    // 休
	WSQiu                    // 囚
	WSSi                     // 死
)

var wangShuaiNames = [5]string{"旺", "相", "休", "囚", "死"}

func (ws WangShuai) String() string { return DecodeWangShuai(ws) }

// DecodeWangShuai returns the Chinese name of a strength stage.
func DecodeWangShuai(ws WangShuai) string {
	if ws >= 0 && int(ws) < len(wangShuaiNames) {
		return wangShuaiNames[ws]
	}
	return ""
}

func (ws WangShuai) MarshalJSON() ([]byte, error) { return json.Marshal(DecodeWangShuai(ws)) }

// EncodeWangShuai parses a strength stage from its Chinese name.
func EncodeWangShuai(s string) (WangShuai, error) {
	for i, n := range wangShuaiNames {
		if n == s {
			return WangShuai(i), nil
		}
	}
	if s == "" {
		return WSNone, nil
	}
	return WSNone, fmt.Errorf("wang_shuai: unknown %q", s)
}

func (ws *WangShuai) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("wang_shuai: expected string, got %s", string(data))
	}
	parsed, err := EncodeWangShuai(s)
	if err != nil {
		return err
	}
	*ws = parsed
	return nil
}

// WangShuaiOf determines the 旺相休囚死 stage for an element and month branch.
func WangShuaiOf(elem Wuxing, yueZhi Zhi) WangShuai {
	if yueZhi < 1 || yueZhi > 12 {
		return -1
	}
	mwx := ZhiWuxing(yueZhi)
	if elem == mwx {
		return WSWang
	}
	if Sheng(mwx, elem) {
		return WSXiang // 月令生该五行 → 令生者相
	}
	if Sheng(elem, mwx) {
		return WSXiu // 该五行生月令 → 生令者休
	}
	if Ke(elem, mwx) {
		return WSQiu // 该五行克月令 → 克令者囚
	}
	return WSSi // 月令克该五行 → 令克者死
}

// -- JSON --------------------------------------------------------------------

func (g Gan) MarshalJSON() ([]byte, error)    { return json.Marshal(DecodeGan(g)) }
func (z Zhi) MarshalJSON() ([]byte, error)    { return json.Marshal(DecodeZhi(z)) }
func (w Wuxing) MarshalJSON() ([]byte, error) { return json.Marshal(DecodeWuxing(w)) }

func (w *Wuxing) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("wuxing must be a string, got %s", string(data))
	}
	parsed, err := EncodeWuxing(name)
	if err != nil {
		return fmt.Errorf("unknown wuxing: %q", name)
	}
	*w = parsed
	return nil
}

func (g *Gan) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("gan must be a string, got %s", string(data))
	}
	if name == "" {
		*g = 0
		return nil
	}
	parsed, err := EncodeGan(name)
	if err != nil {
		return fmt.Errorf("unknown gan: %q", name)
	}
	*g = parsed
	return nil
}

func (z *Zhi) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("zhi must be a string, got %s", string(data))
	}
	if name == "" {
		*z = 0
		return nil
	}
	parsed, err := EncodeZhi(name)
	if err != nil {
		return fmt.Errorf("unknown zhi: %q", name)
	}
	*z = parsed
	return nil
}

// -- Labels ------------------------------------------------------------------

func zhiLabel(s string, ok bool) string {
	if !ok {
		return "未知"
	}
	return s
}

// ZodiacLabel returns the Chinese zodiac animal name, or "未知" if invalid.

func zhiSeason(z Zhi) (string, bool) {
	switch int(z) {
	case 3, 4, 5:
		return "春", true
	case 6, 7, 8:
		return "夏", true
	case 9, 10, 11:
		return "秋", true
	case 12, 1, 2:
		return "冬", true
	}
	return "", false
}

// ZhiSeasonLabel returns the season label ("春"/"夏"/"秋"/"冬") for a zhi.

// ZhiSeasonLabel returns the season label for an earthly branch.
func ZhiSeasonLabel(z Zhi) string { s, ok := zhiSeason(z); return zhiLabel(s, ok) }

// -- ShiShen (十神) ----------------------------------------------------------

// ShiShen classifies the ten-god relationship (十神).

type ShiShen int

const (
	ShiShenBiJian    ShiShen = iota // 比肩
	ShiShenJieCai                   // 劫财
	ShiShenShiShen                  // 食神
	ShiShenShangGuan                // 伤官
	ShiShenPianCai                  // 偏财
	ShiShenZhengCai                 // 正财
	ShiShenQiSha                    // 七杀
	ShiShenZhengGuan                // 正官
	ShiShenPianYin                  // 偏印
	ShiShenZhengYin                 // 正印
)

var shiShenNamesZH = [10]string{
	"比肩", "劫财", "食神", "伤官", "偏财",
	"正财", "七杀", "正官", "偏印", "正印",
}

func (tg ShiShen) String() string { return DecodeShiShen(tg) }

// DecodeShiShen returns the Chinese name of a ten-god.
func DecodeShiShen(tg ShiShen) string {
	if tg >= 0 && int(tg) < len(shiShenNamesZH) {
		return shiShenNamesZH[tg]
	}
	return ""
}

func (tg ShiShen) MarshalJSON() ([]byte, error) {
	return json.Marshal(DecodeShiShen(tg))
}

func (tg *ShiShen) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("shishen must be a string, got %s", string(data))
	}
	parsed, err := EncodeShiShen(name)
	if err != nil {
		return fmt.Errorf("unknown shishen: %q", name)
	}
	*tg = parsed
	return nil
}

// EncodeShiShen converts a Chinese ten-god name to a ShiShen value.

// EncodeShiShen parses a ten-god from its Chinese name.
func EncodeShiShen(s string) (ShiShen, error) {
	for i, name := range shiShenNamesZH {
		if name == s {
			return ShiShen(i), nil
		}
	}
	return -1, fmt.Errorf("unknown shi_shen: %q", s)
}

// XingKind is the 相刑 group type: 无礼/无恩/恃势/自刑.
// Defined in ganzhi (the domain that owns 地支 relations).

type XingKind uint8

const (
	xingUnknown XingKind = iota
	xingWuLi             // wuli 无礼之刑
	xingWuEn             // wuen 无恩之刑
	xingShiShi           // shishi 恃势之刑
	XingKindZi           // zi 自刑
)

var xingKindCodes = [...]string{"", "wuli", "wuen", "shishi", "zi"}
var xingKindNames = [...]string{"", "无礼之刑", "无恩之刑", "恃势之刑", "自刑"}

// DecodeXingKind returns the Chinese name of a 刑 type.
func DecodeXingKind(x XingKind) string { return xingKindNames[x] }

func encodeXingKind(code string) (XingKind, bool) {
	for i, c := range xingKindCodes {
		if c != "" && c == code {
			return XingKind(i), true
		}
	}
	return xingUnknown, false
}
