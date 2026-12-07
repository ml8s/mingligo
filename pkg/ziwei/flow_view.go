package ziwei

import "github.com/ml8s/mingligo/pkg/ganzhi"

// Domain-owned output views of the ziwei flow series. jsonschema tags are
// inert metadata read only when a consumer reflects the type for its schema.

// LiuQiView groups流期干支 into one命理域, isomorphic with the bazi flow layers.

func encodeZhi(value string) Zhi {
	zhi, err := ganzhi.EncodeZhi(value)
	if err != nil {
		return Zhi(0)
	}
	return zhi
}

func palaceIndex(name string) GongIndex {
	for index, label := range gongLabels {
		if label == name {
			return GongIndex(index)
		}
	}
	return GongIndex(0)
}

// LiuQiView groups the flow-period selector facts into one view.
type LiuQiView struct {
	Gan Gan `json:"gan" jsonschema:"流期天干。"`
	Zhi Zhi `json:"zhi" jsonschema:"流期地支。"`
}

// LiuNianOutputView is the wire output of the flow-year capability.
type LiuNianOutputView struct {
	MingGong   GongIndex                `json:"ming_gong" jsonschema:"命宫。"`
	LiuMingZhi Zhi                      `json:"liu_ming_zhi" jsonschema:"流命所在地支（与 is_liu_ming 宫一致）。"`
	LiuQi      LiuQiView                `json:"liu_qi" jsonschema:"流期干支。"`
	SiHua      []FlowTransformationView `json:"si_hua" jsonschema:"四化事实：星、化、落宫（落宫为本命宫序坐标）。"`
	GongWei    []FlowPalaceView         `json:"gong_wei" jsonschema:"流年十二宫盘。"`
	NianJie    LiuNianResolvedView      `json:"nian_jie" jsonschema:"流年农历年界。"`
}

// LiuNianResolvedView pairs the resolved flow-year facts with its selector.
type LiuNianResolvedView struct {
	LiuNianStandardTime string `json:"standard_time" jsonschema:"流年选择器时区标准时间（无 DST）。"`
	LiuNianStartDate    string `json:"start_date" jsonschema:"按选定农历基准取的流年选择日期。"`
	LunarYear           int    `json:"lunar_year" jsonschema:"该日期所在的农历年。"`
	LunarYearStart      string `json:"lunar_year_start" jsonschema:"正月初一公历日（含）。"`
	LunarYearEnd        string `json:"lunar_year_end" jsonschema:"下一正月初一公历日（不含）。"`
	BoundaryDay         bool   `json:"boundary_day" jsonschema:"输入日期是否为正月初一边界日（归入新年）。"`
}

// FlowTransformationView is one 四化 fact inside a flow period.
type FlowTransformationView struct {
	Star   StarIndex `json:"xing" jsonschema:"被化的本命星。"`
	Hua    SiHua     `json:"hua" jsonschema:"化禄/化权/化科/化忌。"`
	Palace GongIndex `json:"gong" jsonschema:"四化落宫：本命宫序坐标（与本命盘 GongWei 对应，非流盘宫名）。"`
}

// FlowPalaceView is one palace fact inside a flow period.
type FlowPalaceView struct {
	Zhi       Zhi       `json:"zhi" jsonschema:"地支。"`
	Gan       Gan       `json:"gan" jsonschema:"宫干（五虎遁）。"`
	Name      GongIndex `json:"name" jsonschema:"流盘宫名（以流命为命宫，非本命宫序）。"`
	Stars     []string  `json:"xing" jsonschema:"流曜。"`
	IsLiuMing bool      `json:"is_liu_ming" jsonschema:"是否流盘命宫。"`
}

// LunarDateView is the lunar date label of a flow period.
type LunarDateView struct {
	Year  int  `json:"year" jsonschema:"农历年。"`
	Month int  `json:"month" jsonschema:"农历月。"`
	Day   int  `json:"day" jsonschema:"农历日。"`
	Leap  bool `json:"leap" jsonschema:"是否闰月。"`
}

// YueJieView is the lunar-month boundary of a flow month.
type YueJieView struct {
	LiuYueStandardTime string                                 `json:"standard_time" jsonschema:"流月选择器时区标准时间（无 DST）。"`
	LiuYueStartDate    string                                 `json:"start_date" jsonschema:"按选定农历基准取的流月选择日期。"`
	Lunar              LunarDateView                          `json:"lunar" jsonschema:"该日期对应的农历日期。"`
	LunarMonthStart    string                                 `json:"lunar_month_start" jsonschema:"农历月初一公历日（含）。"`
	LunarMonthEnd      string                                 `json:"lunar_month_end" jsonschema:"下一农历月初一公历日（不含）。"`
	BoundaryDay        bool                                   `json:"boundary_day" jsonschema:"输入日期是否为农历月初一边界日（归入新月）。"`
	CalendarPeriod     LiuYueResolvedPeriodCalendarPeriodView `json:"li_fa_month" jsonschema:"流月所在日历区间。"`
	FlowMonth          LiuYueResolvedPeriodFlowMonthView      `json:"liu_yue_choice" jsonschema:"流月农历年月。"`
}

// LiuYueOutputView is the wire output of the flow-month capability.
type LiuYueOutputView struct {
	YueJie     YueJieView               `json:"yue_jie" jsonschema:"流月农历月界与月令。"`
	MingGong   GongIndex                `json:"ming_gong" jsonschema:"命宫。"`
	LiuMingZhi Zhi                      `json:"liu_ming_zhi" jsonschema:"流命所在地支（与 is_liu_ming 宫一致）。"`
	LiuQi      LiuQiView                `json:"liu_qi" jsonschema:"流期干支。"`
	SiHua      []FlowTransformationView `json:"si_hua" jsonschema:"四化事实：星、化、落宫（落宫为本命宫序坐标）。"`
	GongWei    []FlowPalaceView         `json:"gong_wei" jsonschema:"流月十二宫盘。"`
}

// LiuYueResolvedPeriodCalendarPeriodView is the calendar-period half of a
// resolved flow month.
type LiuYueResolvedPeriodCalendarPeriodView struct {
	Year     int    `json:"year" jsonschema:"年。"`
	Month    int    `json:"month" jsonschema:"月。"`
	Leap     bool   `json:"leap" jsonschema:"是否闰月。"`
	Half     string `json:"half" jsonschema:"农历半月；whole 为整月，闰月按 first / second 拆分。"`
	DayStart int    `json:"day_start" jsonschema:"流月日段起始农历日序。"`
	DayEnd   int    `json:"day_end" jsonschema:"流月日段结束农历日序。"`
}

// LiuYueResolvedPeriodFlowMonthView is the flow-month half of a resolved
// flow month.
type LiuYueResolvedPeriodFlowMonthView struct {
	Year  int  `json:"year" jsonschema:"年。"`
	Month int  `json:"month" jsonschema:"月。"`
	Leap  bool `json:"leap" jsonschema:"是否闰月。"`
}

// LiuRiJieView locates the flow day in standard civil dates.
type LiuRiJieView struct {
	LiuRiStandardTime string        `json:"standard_time" jsonschema:"流日选择器时区标准时间（无 DST）。"`
	LiuRiStandardDate string        `json:"standard_date" jsonschema:"流日选择器的时区标准日（无 DST）。"`
	Lunar             LunarDateView `json:"lunar" jsonschema:"该日期对应的农历日期。"`
}

// LiuRiOutputView is the wire output of the flow-day capability.
type LiuRiOutputView struct {
	RiJie      LiuRiJieView             `json:"ri_jie" jsonschema:"流日日界。"`
	MingGong   GongIndex                `json:"ming_gong" jsonschema:"命宫。"`
	LiuMingZhi Zhi                      `json:"liu_ming_zhi" jsonschema:"流命所在地支（与 is_liu_ming 宫一致）。"`
	LiuQi      LiuQiView                `json:"liu_qi" jsonschema:"流期干支。"`
	SiHua      []FlowTransformationView `json:"si_hua" jsonschema:"四化事实：星、化、落宫（落宫为本命宫序坐标）。"`
	GongWei    []FlowPalaceView         `json:"gong_wei" jsonschema:"流日十二宫盘。"`
}

// LiuShiChenView is one flow-hour 时辰 fact.
type LiuShiChenView struct {
	LiuShiStandardTime string        `json:"standard_time" jsonschema:"流时选择器时区标准时间（无 DST）。"`
	LiuShiStandardDate string        `json:"standard_date" jsonschema:"流时选择器的时区标准日（无 DST）。"`
	Lunar              LunarDateView `json:"lunar" jsonschema:"该日期对应的农历日期。"`
	Shichen            Zhi           `json:"shichen" jsonschema:"真太阳时时辰；流时干支按当日日柱起五鼠遁（iztro 口径，晚子时不换日干），与八字 HourPillar 的晚子时次日口径不同。"`
}

// LiuShiOutputView is the wire output of the flow-hour capability.
type LiuShiOutputView struct {
	MingGong   GongIndex                `json:"ming_gong" jsonschema:"命宫。"`
	LiuMingZhi Zhi                      `json:"liu_ming_zhi" jsonschema:"流命所在地支（与 is_liu_ming 宫一致）。"`
	LiuQi      LiuQiView                `json:"liu_qi" jsonschema:"流期干支。"`
	SiHua      []FlowTransformationView `json:"si_hua" jsonschema:"四化事实：星、化、落宫（落宫为本命宫序坐标）。"`
	GongWei    []FlowPalaceView         `json:"gong_wei" jsonschema:"流时十二宫盘。"`
	ShiChen    LiuShiChenView           `json:"shi_chen" jsonschema:"流时时辰定位。"`
}

func flowTransformations(src []FlowTransformation) []FlowTransformationView {
	if src == nil {
		return nil
	}
	out := make([]FlowTransformationView, 0, len(src))
	for _, item := range src {
		out = append(out, FlowTransformationView(item))
	}
	return out
}

func flowPalaces(src [12]FlowPalace) []FlowPalaceView {
	out := make([]FlowPalaceView, 0, len(src))
	for _, item := range src {
		stars := make([]string, 0, len(item.Stars))
		for _, star := range item.Stars {
			stars = append(stars, star.Name)
		}
		out = append(out, FlowPalaceView{
			Zhi: item.Zhi, Gan: item.Gan, Name: palaceIndex(item.Name),
			Stars: stars, IsLiuMing: item.IsMing,
		})
	}
	return out
}

func nianJieView(v LiuNianJie) LiuNianResolvedView {
	return LiuNianResolvedView{
		LiuNianStandardTime: v.StandardTime,
		LiuNianStartDate:    v.StartDate,
		LunarYear:           v.LunarYear,
		LunarYearStart:      v.LunarYearStart,
		LunarYearEnd:        v.LunarYearEnd,
		BoundaryDay:         v.BoundaryDay,
	}
}

func yueJieView(v LiuYueJie) YueJieView {
	return YueJieView{
		LiuYueStandardTime: v.StandardTime,
		LiuYueStartDate:    v.StartDate,
		Lunar:              LunarDateView{Year: v.Lunar.Year, Month: v.Lunar.Month, Day: v.Lunar.Day, Leap: v.Lunar.Leap},
		LunarMonthStart:    v.LunarMonthStart,
		LunarMonthEnd:      v.LunarMonthEnd,
		BoundaryDay:        v.BoundaryDay,
		CalendarPeriod: LiuYueResolvedPeriodCalendarPeriodView{
			Year: v.CalendarPeriod.Year, Month: v.CalendarPeriod.Month, Leap: v.CalendarPeriod.Leap,
			Half: v.CalendarPeriod.Half, DayStart: v.CalendarPeriod.DayStart, DayEnd: v.CalendarPeriod.DayEnd,
		},
		FlowMonth: LiuYueResolvedPeriodFlowMonthView{Year: v.FlowMonth.Year, Month: v.FlowMonth.Month, Leap: v.FlowMonth.Leap},
	}
}

func riJieView(v LiuRiJie) LiuRiJieView {
	return LiuRiJieView{
		LiuRiStandardTime: v.StandardTime,
		LiuRiStandardDate: v.StandardDate,
		Lunar:             LunarDateView{Year: v.Lunar.Year, Month: v.Lunar.Month, Day: v.Lunar.Day, Leap: v.Lunar.Leap},
	}
}

func shiChenView(v LiuShiChen) LiuShiChenView {
	return LiuShiChenView{
		LiuShiStandardTime: v.StandardTime,
		LiuShiStandardDate: v.StandardDate,
		Lunar:              LunarDateView{Year: v.Lunar.Year, Month: v.Lunar.Month, Day: v.Lunar.Day, Leap: v.Lunar.Leap},
		Shichen:            encodeZhi(v.Shichen),
	}
}

// View projects the flow-year result onto its output view.
func (v LiuNian) View() LiuNianOutputView {
	return LiuNianOutputView{
		MingGong: v.MingGong, LiuMingZhi: v.LiuMingZhi,
		LiuQi: LiuQiView{Gan: v.Gan, Zhi: v.Zhi},
		SiHua: flowTransformations(v.SiHua), GongWei: flowPalaces(v.GongWei),
		NianJie: nianJieView(v.NianJie),
	}
}

// View projects the flow-month result onto its output view.
func (v LiuYue) View() LiuYueOutputView {
	return LiuYueOutputView{
		MingGong: v.MingGong, LiuMingZhi: v.LiuMingZhi,
		LiuQi: LiuQiView{Gan: v.Gan, Zhi: v.Zhi},
		SiHua: flowTransformations(v.SiHua), GongWei: flowPalaces(v.GongWei),
		YueJie: yueJieView(v.YueJie),
	}
}

// View projects the flow-day result onto its output view.
func (v LiuRi) View() LiuRiOutputView {
	return LiuRiOutputView{
		MingGong: v.MingGong, LiuMingZhi: v.LiuMingZhi,
		LiuQi: LiuQiView{Gan: v.Gan, Zhi: v.Zhi},
		SiHua: flowTransformations(v.SiHua), GongWei: flowPalaces(v.GongWei),
		RiJie: riJieView(v.RiJie),
	}
}

// View projects the flow-hour result onto its output view.
func (v LiuShi) View() LiuShiOutputView {
	return LiuShiOutputView{
		MingGong: v.MingGong, LiuMingZhi: v.LiuMingZhi,
		LiuQi: LiuQiView{Gan: v.Gan, Zhi: v.Zhi},
		SiHua: flowTransformations(v.SiHua), GongWei: flowPalaces(v.GongWei),
		ShiChen: shiChenView(v.ShiChen),
	}
}

// XiaoXianResolvedView pairs the resolved 小限 facts with its selector.
type XiaoXianResolvedView struct {
	StandardTime   string `json:"standard_time" jsonschema:"小限选择器时区标准时间（无 DST）。"`
	LunarYear      int    `json:"lunar_year" jsonschema:"该日期所在的农历年。"`
	LunarYearStart string `json:"lunar_year_start" jsonschema:"正月初一公历日（含）。"`
	LunarYearEnd   string `json:"lunar_year_end" jsonschema:"下一正月初一公历日（不含）。"`
}

// XiaoXianOutputView is the wire output of one 小限 year.
type XiaoXianOutputView struct {
	XuSui    int                  `json:"xu_sui" jsonschema:"虚岁。"`
	Year     int                  `json:"year" jsonschema:"农历年（与年界一致）。"`
	GongIdx  int                  `json:"gong_idx" jsonschema:"小限落宫的本命宫序坐标：命宫为零。"`
	GongName string               `json:"gong_ming" jsonschema:"小限落宫的宫名。"`
	GongZhi  string               `json:"gong_zhi" jsonschema:"小限落宫的宫支。"`
	NianJie  XiaoXianResolvedView `json:"nian_jie" jsonschema:"农历年界。"`
}

// View projects a XiaoXianItem onto its output view.
func (v XiaoXianItem) View() XiaoXianOutputView {
	return XiaoXianOutputView{
		XuSui: v.XuSui, Year: v.NianJie.LunarYear,
		GongIdx: int(v.GongIdx), GongName: gongLabels[v.GongIdx],
		GongZhi: ganzhi.DecodeZhi(v.GongZhi),
		NianJie: XiaoXianResolvedView{
			StandardTime:   v.NianJie.StandardTime,
			LunarYear:      v.NianJie.LunarYear,
			LunarYearStart: v.NianJie.LunarYearStart,
			LunarYearEnd:   v.NianJie.LunarYearEnd,
		},
	}
}
