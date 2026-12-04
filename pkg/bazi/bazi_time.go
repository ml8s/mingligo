package bazi

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// LiuRiTime is the resolved day-level time for 流日: a civil date and its
// day pillar. Computation consumes this value; it must not re-derive the date.

type LiuRiTime struct {
	Standard     time.Time      `json:"-"`
	Location     *time.Location `json:"-"`
	Longitude    float64        `json:"longitude"`
	Date         tianwen.Date   `json:"date"`
	StandardDate tianwen.Date   `json:"standard_date"`
	RiGan        ganzhi.Gan     `json:"ri_gan"`
	RiZhi        ganzhi.Zhi     `json:"ri_zhi"`
}

// resolveLiuRiTime resolves the day pillar of a civil date. The day pillar is
// the almanac day pillar of that date; apparent-solar-time boundaries belong to
// 流时, not to the day-level projection.

func resolveLiuRiTimeForDate(date tianwen.Date) (LiuRiTime, error) {
	if err := date.Validate(); err != nil {
		return LiuRiTime{}, err
	}
	zhu := tianwen.RiZhu(date.Time())
	return LiuRiTime{
		Date:         date,
		StandardDate: date,
		RiGan:        zhu.Gan,
		RiZhi:        zhu.Zhi,
	}, nil
}

// resolveLiuRiTime resolves the day pillar for a standard time. The day
// pillar uses the local LAST date; StandardDate is echoed for
// audit. The observer's local date is not substituted for the LAST date.

func resolveLiuRiTime(standard time.Time, loc *time.Location, longitude float64) (LiuRiTime, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return LiuRiTime{}, err
	}
	if longitude < -180 || longitude > 180 {
		return LiuRiTime{}, fmt.Errorf("liuri: longitude must be within [-180,180], got %v", longitude)
	}
	if loc == nil {
		loc = time.UTC
	}
	last := tianwen.ApparentSolarFromStandard(standard, longitude)
	lastDate := tianwen.DateOf(last)
	pillar := tianwen.RiZhu(lastDate.Time())
	return LiuRiTime{
		Standard:     standard,
		Location:     loc,
		Longitude:    longitude,
		Date:         lastDate,
		StandardDate: tianwen.StandardDate(standard, loc),
		RiGan:        pillar.Gan,
		RiZhi:        pillar.Zhi,
	}, nil
}

// NextLiuRiTime returns the next day's resolved time. Standard-time values use
// the next apparent-solar day; date-based values advance by one civil date.

func nextLiuRiTime(t LiuRiTime) (LiuRiTime, error) {
	if t.Standard.IsZero() {
		return resolveLiuRiTimeForDate(t.Date.AddDays(1))
	}
	if t.Location == nil {
		return LiuRiTime{}, fmt.Errorf("liuri: location is required for series")
	}
	next, err := tianwen.NextApparentSolarDay(t.Standard, t.Longitude)
	if err != nil {
		return LiuRiTime{}, fmt.Errorf("liuri: %w", err)
	}
	return resolveLiuRiTime(next, t.Location, t.Longitude)
}

// LiuNianTime is the resolved year-level time for 流年. Start is the 立春
// civil date of the year; End is the next 立春 date (exclusive).

type LiuNianTime struct {
	Standard     time.Time      `json:"-"`
	Location     *time.Location `json:"-"`
	LichunYear   int            `json:"lichun_year"`
	NianGan      ganzhi.Gan     `json:"nian_gan"`
	NianZhi      ganzhi.Zhi     `json:"nian_zhi"`
	Start        tianwen.Date   `json:"start"`
	End          tianwen.Date   `json:"end"`
	StartInstant time.Time      `json:"-"`
	BoundaryDay  bool           `json:"boundary_day"`
}

// resolveLiuNianTime resolves the 立春 year containing date and its year
// pillar. The 立春 boundary date belongs to the new year.

func resolveLiuNianTimeForDate(date tianwen.Date) (LiuNianTime, error) {
	ly, err := tianwen.LichunYearOf(date)
	if err != nil {
		return LiuNianTime{}, err
	}
	// The year pillar is constant inside the resolved 立春 year; the mid-year
	// The standard time is only an implementation detail of NianZhu.

	pillar := tianwen.NianZhu(tianwen.NewDate(ly.Year, 6, 15).Time())
	return LiuNianTime{
		LichunYear:   ly.Year,
		NianGan:      pillar.Gan,
		NianZhi:      pillar.Zhi,
		Start:        ly.Start,
		End:          ly.End,
		StartInstant: tianwen.SolarTermTime(ly.Year, 315),
		BoundaryDay:  ly.BoundaryDay,
	}, nil
}

// LiuYueTime is the resolved month-level time for 流月. JieqiMonth is 1=寅 ..
// 12=丑; Start is the 节 civil date and End is the next 节 date (exclusive).

type LiuYueTime struct {
	Standard     time.Time      `json:"-"`
	Location     *time.Location `json:"-"`
	Date         tianwen.Date   `json:"date"`
	LichunYear   int            `json:"lichun_year"`
	JieqiMonth   int            `json:"jieqi_month"`
	YueGan       ganzhi.Gan     `json:"yue_gan"`
	YueZhi       ganzhi.Zhi     `json:"yue_zhi"`
	Start        tianwen.Date   `json:"start"`
	End          tianwen.Date   `json:"end"`
	StartInstant time.Time      `json:"-"`
	EndInstant   time.Time      `json:"-"`
	BoundaryDay  bool           `json:"boundary_day"`
}

// resolveLiuNianTime resolves the 立春 year containing a standard time.
// The year boundary is compared as an instant; Start/End are local dates.

func resolveLiuNianTime(standard time.Time, loc *time.Location) (LiuNianTime, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return LiuNianTime{}, err
	}
	if loc == nil {
		loc = time.UTC
	}
	ly, err := tianwen.LichunYearFromInstant(standard)
	if err != nil {
		return LiuNianTime{}, err
	}
	pillar := tianwen.NianZhu(tianwen.NewDate(ly.Year, 6, 15).Time())
	start := tianwen.StandardDate(ly.Start, loc)
	end := tianwen.StandardDate(ly.End, loc)
	return LiuNianTime{
		Standard:     standard,
		Location:     loc,
		LichunYear:   ly.Year,
		NianGan:      pillar.Gan,
		NianZhi:      pillar.Zhi,
		Start:        start,
		End:          end,
		StartInstant: ly.Start,
		BoundaryDay:  tianwen.StandardDate(standard, loc) == start,
	}, nil
}

// nextLiuNianTime returns the next 立春 year's resolved time from an
// standard-time resolved period.

func nextLiuNianTime(t LiuNianTime, loc *time.Location) (LiuNianTime, error) {
	return resolveLiuNianTime(tianwen.SolarTermTime(t.LichunYear+1, 315), loc)
}

// resolveLiuYueTime resolves the solar-term month containing an absolute
// standard time. The 节 boundary is compared as an instant; dates are local.

func resolveLiuYueTime(standard time.Time, loc *time.Location) (LiuYueTime, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return LiuYueTime{}, err
	}
	if loc == nil {
		loc = time.UTC
	}
	window, err := tianwen.JieqiMonth(standard, loc)
	if err != nil {
		return LiuYueTime{}, err
	}
	nian, err := resolveLiuNianTime(standard, loc)
	if err != nil {
		return LiuYueTime{}, err
	}
	pillar := tianwen.YueZhuFromYearGan(nian.NianGan, window.Index)
	return LiuYueTime{
		Standard:     standard,
		Location:     loc,
		Date:         tianwen.StandardDate(standard, loc),
		LichunYear:   nian.LichunYear,
		JieqiMonth:   window.Index + 1,
		YueGan:       pillar.Gan,
		YueZhi:       pillar.Zhi,
		Start:        window.Start,
		End:          window.End,
		StartInstant: window.StartInstant,
		EndInstant:   window.EndInstant,
		BoundaryDay:  window.BoundaryDay,
	}, nil
}

// nextLiuYueTime returns the next solar-term month from a standard-time
// resolved period.

func nextLiuYueTime(t LiuYueTime, loc *time.Location) (LiuYueTime, error) {
	return resolveLiuYueTime(t.EndInstant, loc)
}

// LiuShiTime is the resolved hour-level time for 流时. Standard, Location and
// Longitude are retained so the series can advance one hour at a time.

type LiuShiTime struct {
	Standard     time.Time      `json:"-"`
	Location     *time.Location `json:"-"`
	Longitude    float64        `json:"longitude"`
	StandardDate tianwen.Date   `json:"standard_date"`
	LastDate     tianwen.Date   `json:"last_date"`
	Shichen      ganzhi.Zhi     `json:"shichen"`
	ShiGan       ganzhi.Gan     `json:"shi_gan"`
	ShiZhi       ganzhi.Zhi     `json:"shi_zhi"`
	LateZi       bool           `json:"-"` // 真太阳 23:00-24:00，日柱按次日
}

// resolveLiuShiTime derives the LAST hour pillar for a standard time. The hour
// gan follows 五鼠遁; the late 子时 (23:00-24:00 LAST) uses the next day's day
// gan, matching the repository's zi_shi_rule.

func resolveLiuShiTime(standard time.Time, loc *time.Location, longitude float64) (LiuShiTime, error) {
	if err := tianwen.CheckSupportedTime(standard); err != nil {
		return LiuShiTime{}, err
	}
	if longitude < -180 || longitude > 180 {
		return LiuShiTime{}, fmt.Errorf("liushi: longitude must be within [-180,180], got %v", longitude)
	}
	if loc == nil {
		loc = time.UTC
	}

	last := tianwen.ApparentSolarFromStandard(standard, longitude)
	standardDate := tianwen.StandardDate(standard, loc)
	lastDate := tianwen.DateOf(last)
	shichen := tianwen.ShichenOf(last)

	lateZi := last.Hour() >= 23
	dayGanDate := lastDate
	if lateZi {
		dayGanDate = lastDate.AddDays(1)
	}
	dayPillar := tianwen.RiZhu(dayGanDate.Time())
	shiGan := ganzhi.Gan(((int(dayPillar.Gan)*2 + int(shichen) - 2) % 10))
	if shiGan == 0 {
		shiGan = 10
	}

	return LiuShiTime{
		Standard:     standard,
		Location:     loc,
		Longitude:    longitude,
		StandardDate: standardDate,
		LastDate:     lastDate,
		Shichen:      shichen,
		ShiGan:       shiGan,
		ShiZhi:       shichen,
	}, nil
}

// NextLiuShiTime advances one apparent-solar 时辰.

func nextLiuShiTime(t LiuShiTime) (LiuShiTime, error) {
	if t.Location == nil {
		return LiuShiTime{}, fmt.Errorf("liushi: location is required for series")
	}
	next, err := tianwen.NextApparentSolarShichen(t.Standard, t.Longitude)
	if err != nil {
		return LiuShiTime{}, fmt.Errorf("liushi: %w", err)
	}
	return resolveLiuShiTime(next, t.Location, t.Longitude)
}
