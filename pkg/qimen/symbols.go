package qimen

import (
	"encoding/json"
	"fmt"
)

// EncodePalaceIndex converts a Chinese gong name to a GongIndex value.

func encodePalaceIndex(s string) (GongIndex, error) {
	for i := 1; i <= 9; i++ {
		if gongNames[i] == s {
			return GongIndex(i), nil
		}
	}
	return 0, fmt.Errorf("unknown gong: %q", s)
}

// EncodeStarIndex converts a Chinese star name to a StarIndex value.

func encodeStarIndex(s string) (StarIndex, error) {
	for i := 1; i <= 9; i++ {
		if starNames[i] == s {
			return StarIndex(i), nil
		}
	}
	return 0, fmt.Errorf("unknown star: %q", s)
}

// EncodeDoorIndex converts a Chinese door name to a DoorIndex value.

func encodeDoorIndex(s string) (DoorIndex, error) {
	for i := 1; i <= len(doorNames)-1; i++ {
		if doorNames[i]+"门" == s {
			return DoorIndex(i), nil
		}
	}
	return 0, fmt.Errorf("unknown door: %q", s)
}

// EncodeSpiritIndex converts a Chinese spirit name to a SpiritIndex value.

func encodeSpiritIndex(s string) (SpiritIndex, error) {
	if s == "太常" {
		return SpiritTaiChang, nil
	}
	for i := 1; i <= 8; i++ {
		if SpiritIndex(i).YangName() == s || SpiritIndex(i).YinName() == s {
			return SpiritIndex(i), nil
		}
	}
	return 0, fmt.Errorf("unknown spirit: %q", s)
}

// WuxingRelation is a qimen-domain symbol for a five-element relation between
// two members (a star and a gong, or 日 and 时). The relation key is stable and
// has a reverse mapping to its catalog identifier.
type WuxingRelation uint8

const (
	wrSame              WuxingRelation = iota // same
	wrGongGeneratesXing                       // gong_generates_xing
	wrXingGeneratesGong                       // xing_generates_gong
	wrXingControlsGong                        // xing_controls_gong
	wrGongControlsXing                        // gong_controls_xing
	wrRiGeneratesShi                          // ri_generates_shi
	wrShiGeneratesRi                          // shi_generates_ri
	wrRiControlsShi                           // ri_controls_shi
	wrShiControlsRi                           // shi_controls_ri
)

var wuxingRelationNames = [...]string{
	"same", "gong_generates_xing", "xing_generates_gong",
	"xing_controls_gong", "gong_controls_xing",
	"ri_generates_shi", "shi_generates_ri",
	"ri_controls_shi", "shi_controls_ri",
}

// DecodeWuxingRelation decodes a WuxingRelation symbol into its display text (authoritative mapping).

func decodeWuxingRelation(v WuxingRelation) string {
	if int(v) < len(wuxingRelationNames) {
		return wuxingRelationNames[v]
	}
	return ""
}

func encodeWuxingRelation(name string) (WuxingRelation, bool) {
	for i, n := range wuxingRelationNames {
		if n == name {
			return WuxingRelation(i), true
		}
	}
	return 0, false
}

// Yuan is the qimen-domain symbol for the upper/middle/lower 元 of a
// solar-term or fu-tou cycle.
type Yuan uint8

// YuanShang..YuanXia enumerate the three 60-year 元.
const (
	YuanShang Yuan = iota // 上元
	YuanZhong             // 中元
	YuanXia               // 下元
)

var yuanLabels = [...]string{"上元", "中元", "下元"}

// decodeYuan decodes a Yuan symbol into its display text (authoritative mapping).

func decodeYuan(v Yuan) string {
	if int(v) < len(yuanLabels) {
		return yuanLabels[v]
	}
	return ""
}

func encodeYuan(name string) (Yuan, bool) {
	for i, n := range yuanLabels {
		if n == name {
			return Yuan(i), true
		}
	}
	return 0, false
}

// ZhiRunState is the qimen-domain symbol for the 置闰 state of a dingju.
type ZhiRunState uint8

const (
	zsNone   ZhiRunState = iota // 无置闰状态（非置闰法）
	zsExact                     // exact 正授
	zsAhead                     // ahead 超神
	zsBehind                    // behind 接气
	zsRepeat                    // repeat 置闰
)

var zhiRunStateNamesByKey = [...]string{"", "exact", "ahead", "behind", "repeat"}
var zhiRunStateLabels = [...]string{"", "正授", "超神", "接气", "置闰"}

// DecodeZhiRunState decodes a ZhiRunState symbol into its display text (authoritative mapping).

func decodeZhiRunState(v ZhiRunState) string {
	if int(v) < len(zhiRunStateLabels) {
		return zhiRunStateLabels[v]
	}
	return ""
}

// Key returns the stable wire key of the 置闰 state.
func (s ZhiRunState) Key() string {
	if int(s) < len(zhiRunStateNamesByKey) {
		return zhiRunStateNamesByKey[s]
	}
	return ""
}

func encodeZhiRunState(key string) (ZhiRunState, bool) {
	for i, n := range zhiRunStateNamesByKey {
		if n == key && key != "" {
			return ZhiRunState(i), true
		}
	}
	return 0, false
}

// DunSource is the qimen-domain symbol for how 遁阴阳 is selected in the
// twelve-minute quarter method.
type DunSource uint8

const (
	dsHourBranch DunSource = iota // hour_branch
	dsSolarTerm                   // solar_term
)

var dunSourceNames = [...]string{"hour_branch", "solar_term"}

// DecodeDunSource decodes a DunSource symbol into its display text (authoritative mapping).

func decodeDunSource(v DunSource) string {
	if int(v) < len(dunSourceNames) {
		return dunSourceNames[v]
	}
	return ""
}

// MarshalJSON decodes an DunSource value into its display text for JSON.
func (d DunSource) MarshalJSON() ([]byte, error) { return json.Marshal(decodeDunSource(d)) }

func encodeDunSource(name string) (DunSource, bool) {
	for i, n := range dunSourceNames {
		if n == name {
			return DunSource(i), true
		}
	}
	return 0, false
}

// HourBoundary is the qimen-domain symbol for the hour-start boundary used by
// the twelve-minute quarter method.
type HourBoundary uint8

const (
	hbLateZi  HourBoundary = iota // late_zi
	hbZiZheng                     // zi_zheng
)

var hourBoundaryNames = [...]string{"late_zi", "zi_zheng"}

// DecodeHourBoundary decodes a HourBoundary symbol into its display text (authoritative mapping).

func decodeHourBoundary(v HourBoundary) string {
	if int(v) < len(hourBoundaryNames) {
		return hourBoundaryNames[v]
	}
	return ""
}

// MarshalJSON decodes an HourBoundary value into its display text for JSON.
func (h HourBoundary) MarshalJSON() ([]byte, error) { return json.Marshal(decodeHourBoundary(h)) }

func encodeHourBoundary(name string) (HourBoundary, bool) {
	for i, n := range hourBoundaryNames {
		if n == name {
			return HourBoundary(i), true
		}
	}
	return 0, false
}

// DingjuMethod selects a stable method for determining the Qimen ju (局数).
type DingjuMethod string

// DingjuChaiBu..DingjuMaoShan enumerate the 定局 methods.
const (
	DingjuChaiBu  DingjuMethod = "chaibu"
	DingjuZhiRun  DingjuMethod = "zhirun"
	DingjuMaoShan DingjuMethod = "maoshan"
	DingjuNone    DingjuMethod = "none"
)

// EncodeDingjuMethod validates a dingju-method identifier.

func encodeDingjuMethod(value string) (DingjuMethod, error) {
	switch DingjuMethod(value) {
	case DingjuChaiBu, DingjuZhiRun, DingjuMaoShan, DingjuNone:
		return DingjuMethod(value), nil
	default:
		return "", fmt.Errorf(
			"%w: unknown dingju method %q: must be chaibu, zhirun, maoshan or none",
			ErrUnknownMethod, value,
		)
	}
}

// DecodeDingjuMethod decodes a DingjuMethod symbol into its display text.

func decodeDingjuMethod(v DingjuMethod) string { return string(v) }

// QuarterRule selects a named Kejia time-division rule.
type QuarterRule string

// QuarterTenMinuteSanYuan..TwelveMinuteTenDivision name the Kejia rules.
const (
	QuarterTenMinuteSanYuan        QuarterRule = "ten_minute_sanyuan"
	QuarterTwelveMinuteTenDivision QuarterRule = "twelve_minute_ten_division"
)

// EncodeQuarterRule validates a Kejia rule identifier.

func encodeQuarterRule(value string) (QuarterRule, error) {
	switch QuarterRule(value) {
	case QuarterTenMinuteSanYuan, QuarterTwelveMinuteTenDivision:
		return QuarterRule(value), nil
	default:
		return "", fmt.Errorf(
			"%w: unknown quarter rule %q: must be ten_minute_sanyuan or twelve_minute_ten_division",
			ErrUnknownMethod, value,
		)
	}
}

// DecodeQuarterRule decodes a QuarterRule symbol into its display text.

func decodeQuarterRule(v QuarterRule) string { return string(v) }

// Scope selects the chart's time layer and duty pillar.
type Scope string

// ScopeHour..ScopeYear enumerate the five time scopes.
const (
	ScopeHour    Scope = "hour"
	ScopeDay     Scope = "day"
	ScopeQuarter Scope = "quarter"
	ScopeMonth   Scope = "month"
	ScopeYear    Scope = "year"
)

// EncodeScope validates a time-scope identifier.

func encodeScope(value string) (Scope, error) {
	switch Scope(value) {
	case ScopeHour, ScopeDay, ScopeQuarter, ScopeMonth, ScopeYear:
		return Scope(value), nil
	default:
		return "", fmt.Errorf("%w: unknown scope %q: must be hour, day, quarter, month or year",
			ErrUnknownMethod, value)
	}
}

// DecodeScope decodes a Scope symbol into its display text.

func decodeScope(v Scope) string { return string(v) }

// School selects a plate geometry and its spirit convention.
type School string

// SchoolZhuanPan..JinhanYuJing enumerate the four plate schools.
const (
	SchoolZhuanPan     School = "zhuanpan"
	SchoolLuoShuFeiPan School = "luoshu_feipan"
	SchoolMingFaFeiPan School = "mingfa_feipan"
	SchoolJinhanYuJing School = "jinhan_yujing"
)

// EncodeSchool validates a plate-school identifier.

func encodeSchool(value string) (School, error) {
	switch School(value) {
	case SchoolZhuanPan, SchoolLuoShuFeiPan, SchoolMingFaFeiPan, SchoolJinhanYuJing:
		return School(value), nil
	default:
		return "", fmt.Errorf(
			"%w: unknown school %q: must be zhuanpan, luoshu_feipan, mingfa_feipan or jinhan_yujing",
			ErrUnknownMethod, value,
		)
	}
}

// DecodeSchool decodes a School symbol into its display text.

func decodeSchool(v School) string { return string(v) }

// GongIndex is a 洛书九宫 index:
// 1=坎, 2=坤, 3=震, 4=巽, 5=中, 6=乾, 7=兑, 8=艮, 9=离.
type GongIndex int

// GongKan..GongLi enumerate the nine palaces in Luoshu order.
const (
	GongKan GongIndex = 1 + iota
	GongKun
	GongZhen
	GongXun
	GongZhong
	GongQian
	GongDui
	GongGen
	GongLi
)

var gongNames = [10]string{"", "坎", "坤", "震", "巽", "中", "乾", "兑", "艮", "离"}

// decodeGongIndex decodes a GongIndex symbol into its display text (authoritative mapping).

func decodeGongIndex(v GongIndex) string {
	if v >= 1 && v <= 9 {
		return gongNames[v]
	}
	return "?"
}

// MarshalJSON decodes an GongIndex value into its display text for JSON.
func (p GongIndex) MarshalJSON() ([]byte, error) {
	return json.Marshal(decodeGongIndex(p))
}

// UnmarshalJSON parses a GongIndex from its display text; unknown names fail.
func (p *GongIndex) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("gong must be a string, got %s", string(data))
	}
	v, err := encodePalaceIndex(s)
	if err != nil {
		return err
	}
	*p = v
	return nil
}

// StarIndex represents one of the 九星 (nine stars).
type StarIndex int

// StarTianPeng..enumerate the nine stars in canonical order.
const (
	StarTianPeng StarIndex = 1 + iota
	StarTianRui
	StarTianChong
	StarTianFu
	StarTianQin
	StarTianXin
	StarTianZhu
	StarTianRen
	StarTianYing
)

var starNames = [10]string{"", "天蓬", "天芮", "天冲", "天辅", "天禽", "天心", "天柱", "天任", "天英"}

// decodeStarIndex decodes a StarIndex symbol into its display text (authoritative mapping).

func decodeStarIndex(v StarIndex) string {
	if v >= 1 && v <= 9 {
		return starNames[v]
	}
	return "?"
}

// MarshalJSON decodes an StarIndex value into its display text for JSON.
func (s StarIndex) MarshalJSON() ([]byte, error) {
	return json.Marshal(decodeStarIndex(s))
}

// UnmarshalJSON parses a StarIndex from its display text; unknown names fail.
func (s *StarIndex) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("star must be a string (e.g. \"天蓬\"), got %s", string(data))
	}
	v, err := encodeStarIndex(name)
	if err != nil {
		return err
	}
	*s = v
	return nil
}

// DoorIndex represents the eight doors and the Ming Fa center door.
type DoorIndex int

// DoorXiu..enumerate the eight doors in canonical order.
const (
	DoorXiu DoorIndex = 1 + iota
	DoorSheng
	DoorShang
	DoorDu
	DoorJing
	DoorSi
	DoorJingMen
	DoorKai
	DoorZhong
)

var doorNames = [10]string{"", "休", "生", "伤", "杜", "景", "死", "惊", "开", "中"}

// DecodeDoorIndex decodes a DoorIndex symbol into its display text (authoritative mapping).

func decodeDoorIndex(v DoorIndex) string {
	if v >= 1 && v <= 9 {
		return doorNames[v] + "门"
	}
	return "?"
}

// MarshalJSON decodes an DoorIndex value into its display text for JSON.
func (d DoorIndex) MarshalJSON() ([]byte, error) {
	return json.Marshal(decodeDoorIndex(d))
}

// UnmarshalJSON parses a DoorIndex from its display text; unknown names fail.
func (d *DoorIndex) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("door must be a string (e.g. \"休门\"), got %s", string(data))
	}
	v, err := encodeDoorIndex(name)
	if err != nil {
		return err
	}
	*d = v
	return nil
}

// SpiritIndex represents the rotate-plate 八神 and the fly-plate ninth spirit.
type SpiritIndex int

// SpiritZhiFu..enumerate the eight spirits in canonical order.
const (
	SpiritZhiFu SpiritIndex = 1 + iota
	SpiritTengShe
	SpiritTaiYin
	SpiritLiuHe
	SpiritGouChen // 阳遁=勾陈, 阴遁=白虎
	SpiritZhuQue  // 阳遁=朱雀, 阴遁=玄武
	SpiritJiuDi
	SpiritJiuTian
	SpiritTaiChang
)

// spiritKeys are stable cross-school identifiers for the shared spirit slots.
// A key denotes the slot's identity (e.g. gouchen), never its school/yin-dun
// dependent display name (e.g. baihu), so it stays constant across schools.

var spiritKeys = [10]string{
	"", "zhifu", "tengshe", "taiyin", "liuhe", "gouchen", "zhuque", "jiudi", "jiutian", "taichang",
}

// DecodeSpiritKey returns the stable cross-school key for a spirit slot.

func decodeSpiritKey(s SpiritIndex) string {
	if s >= 1 && s <= 9 {
		return spiritKeys[s]
	}
	return ""
}

// YangSpiritNames returns the spirit name for 阳遁.

// YangName returns the spirit name under 阳遁 order.
func (s SpiritIndex) YangName() string {
	if s >= 1 && int(s) < len(spiritYangNames) {
		if spiritYangNames[s] != "" {
			return spiritYangNames[s]
		}
	}
	if s >= 1 && int(s) < len(flySpiritNames) && flySpiritNames[s] != "" {
		return flySpiritNames[s]
	}
	return "?"
}

// YinName returns the spirit name for 阴遁.
func (s SpiritIndex) YinName() string {
	if s >= 1 && int(s) < len(spiritYinNames) {
		if spiritYinNames[s] != "" {
			return spiritYinNames[s]
		}
	}
	if s >= 1 && int(s) < len(flySpiritNames) && flySpiritNames[s] != "" {
		return flySpiritNames[s]
	}
	return "?"
}

// UnmarshalJSON accepts a spirit name (值符/螣蛇/…).
func (s *SpiritIndex) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("spirit must be a string, got %s", string(data))
	}
	v, err := encodeSpiritIndex(name)
	if err != nil {
		return err
	}
	*s = v
	return nil
}

// DutyStarPosition is the qimen-domain symbol for a duty star's required
// position relative to its home palace.
type DutyStarPosition uint8

const (
	dspNone     DutyStarPosition = iota // 未指定
	dspHome                             // home 本位
	dspOpposite                         // opposite 对冲
)

func encodeDutyStarPosition(name string) (DutyStarPosition, bool) {
	switch name {
	case "home":
		return dspHome, true
	case "opposite":
		return dspOpposite, true
	default:
		return 0, false
	}
}

// PillarLevel is the qimen-domain symbol for a four-pillar level.
type PillarLevel uint8

const (
	levelYear  PillarLevel = iota // year
	levelMonth                    // month
	levelDay                      // day
	levelHour                     // hour
)

var pillarLevelNames = [...]string{"year", "month", "day", "hour"}

// DecodePillarLevel decodes a PillarLevel symbol into its display text (authoritative mapping).

func decodePillarLevel(v PillarLevel) string {
	if int(v) < len(pillarLevelNames) {
		return pillarLevelNames[v]
	}
	return ""
}

// MarshalJSON decodes an PillarLevel value into its display text for JSON.
func (l PillarLevel) MarshalJSON() ([]byte, error) { return json.Marshal(decodePillarLevel(l)) }

func encodePillarLevel(name string) (PillarLevel, bool) {
	for i, n := range pillarLevelNames {
		if n == name {
			return PillarLevel(i), true
		}
	}
	return 0, false
}

// ElementRelation is the five-element relation between two elements (same /
// generates / controls / generated_by / controlled_by). Its value is the
// stable output code. Shared by hour-palace facts and palace-pair relations.
type ElementRelation string

const (
	elementSame         ElementRelation = "same"
	elementGenerates    ElementRelation = "generates"
	elementControls     ElementRelation = "controls"
	elementGeneratedBy  ElementRelation = "generated_by"
	elementControlledBy ElementRelation = "controlled_by"
)

// LeadPillarKind selects which pillar leads a chart.
type LeadPillarKind string

// MethodSourceKind selects how the ju (局) is determined.
type MethodSourceKind string

// FeatureKind is an optional catalog feature.
type FeatureKind string

// DayBoundaryKind selects the day-boundary convention.
type DayBoundaryKind string

const (
	featureWuBuYuShi FeatureKind = "wu_bu_yu_shi"
)

func decodeMethodSourceKind(m MethodSourceKind) string { return string(m) }
func decodeDayBoundaryKind(d DayBoundaryKind) string   { return string(d) }

// YingQiRuleType selects a 应期 date-match rule.
type YingQiRuleType string

// YingQiRuleMaXing..enumerate the 应期 rule kinds.
const (
	YingQiRuleMaXing   YingQiRuleType = "ma_xing"
	YingQiRuleKongWang YingQiRuleType = "kong_wang"
	YingQiRuleDutyStar YingQiRuleType = "duty_star"
	YingQiRuleDutyDoor YingQiRuleType = "duty_door"
)

// YingQiMatchKind selects same/opposite branch matching.
type YingQiMatchKind string

const (
	yingQiMatchSame     YingQiMatchKind = "same"
	yingQiMatchOpposite YingQiMatchKind = "opposite"
)

// UnmarshalJSON parses a DunSource from its display text; unknown names fail.
func (d *DunSource) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	decoded, ok := encodeDunSource(name)
	if !ok || decodeDunSource(decoded) != name {
		return fmt.Errorf("unknown dun source %q", name)
	}
	*d = decoded
	return nil
}

// UnmarshalJSON parses a HourBoundary from its display text; unknown names fail.
func (h *HourBoundary) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	decoded, ok := encodeHourBoundary(name)
	if !ok || decodeHourBoundary(decoded) != name {
		return fmt.Errorf("unknown hour boundary %q", name)
	}
	*h = decoded
	return nil
}

// UnmarshalJSON parses a PillarLevel from its display text; unknown names fail.
func (l *PillarLevel) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	decoded, ok := encodePillarLevel(name)
	if !ok || decodePillarLevel(decoded) != name {
		return fmt.Errorf("unknown pillar level %q", name)
	}
	*l = decoded
	return nil
}
