package bazi

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// cstLocation 八字排盘基准时区（北京时间）。
var cstLocation = time.FixedZone("CST", 8*3600)

// DaYun direction constants.
const (
	DirShunPai = "顺排"
	DirNiPai   = "逆排"
)

// DaYunStep holds one 10-year fortune step in the big fortune cycle.
type DaYunStep struct {
	Gan       ganzhi.Gan     `json:"gan"`
	Zhi       ganzhi.Zhi     `json:"zhi"`
	StartDate string         `json:"start_date"` // 本步起始公历日 YYYY-MM-DD
	EndDate   string         `json:"end_date"`   // 本步末日 YYYY-MM-DD（= 下步起始日前一天）
	StartYear int            `json:"start_year"` // 本步起始公历年（供流年窗口计算使用，免虚岁换算）
	EndYear   int            `json:"end_year"`   // 本步结束公历年
	Name      string         `json:"name"`
	Element   ganzhi.Wuxing  `json:"wuxing"`
	ShiShen   ganzhi.ShiShen `json:"shi_shen"`
	Rooted    *bool          `json:"rooted,omitempty"`
	RootRefs  []DaYunRootRef `json:"root_refs,omitempty"`
}

// DaYunRootRef explains why a dayun stem is rooted. A sitting branch counts
// only by its main qi; natal roots come from hidden stems.
type DaYunRootRef struct {
	Source string `json:"source"`
	Pillar string `json:"zhu,omitempty"`
	Stem   string `json:"gan"`
	Branch string `json:"zhi"`
}

// DaYun holds the big fortune (大运) cycle for a bazi chart.
type DaYun struct {
	StartDate       string      `json:"start_date"`        // 起运公历日 YYYY-MM-DD（出生 + start_*_after 偏移）
	StartYearAfter  int         `json:"start_year_after"`  // 出生后整年数（对齐 lunar）
	StartMonthAfter int         `json:"start_month_after"` // 余月
	StartDayAfter   int         `json:"start_day_after"`   // 余日
	Direction       string      `json:"direction"`
	Steps           []DaYunStep `json:"steps"`
}

// Validate ensures a DaYun sequence is complete enough for deterministic flow
// projections. Derived methods must fail closed rather than treating an empty
// sequence as the absence of a current step.
func (d *DaYun) Validate() error {
	if d == nil {
		return fmt.Errorf("nil DaYun")
	}
	switch d.Direction {
	case DirShunPai, DirNiPai:
	default:
		return fmt.Errorf("invalid direction %q", d.Direction)
	}
	if len(d.Steps) == 0 {
		return fmt.Errorf("steps are empty")
	}
	for i, step := range d.Steps {
		if err := step.Gan.Validate(); err != nil {
			return fmt.Errorf("step %d gan: %w", i, err)
		}
		if err := step.Zhi.Validate(); err != nil {
			return fmt.Errorf("step %d zhi: %w", i, err)
		}
		if step.StartDate == "" || step.EndDate == "" || step.Name == "" ||
			step.Element < ganzhi.WxMu || step.Element > ganzhi.WxShui ||
			step.ShiShen < 0 || step.ShiShen > ganzhi.ShiShenZhengYin ||
			step.StartYear <= 0 || step.EndYear <= 0 {
			return fmt.Errorf("step %d has incomplete facts", i)
		}
	}
	return nil
}

// Clone returns a deep copy of the 10-year sequence.
func (d *DaYun) Clone() *DaYun {
	if d == nil {
		return nil
	}
	out := *d
	out.Steps = append([]DaYunStep(nil), d.Steps...)
	for i, step := range out.Steps {
		out.Steps[i] = step.Clone()
	}
	return &out
}

// Clone returns a deep copy of one step.
func (s DaYunStep) Clone() DaYunStep {
	out := s
	out.RootRefs = append([]DaYunRootRef(nil), s.RootRefs...)
	if s.Rooted != nil {
		rooted := *s.Rooted
		out.Rooted = &rooted
	}
	return out
}

type daYunSteps struct {
	startAge  int
	startY    int
	startM    int
	startD    int
	direction string
	steps     []ganzhi.Zhu
}

// computeDaYunSteps 以 Gregorian time（gt）与节气瞬时同帧计算起运；
// 起运只取决于出生瞬时到节的距离，不应随经度变化。
func computeDaYunSteps(gt time.Time, month ganzhi.Zhu, nianGan ganzhi.Gan, gender ganzhi.Gender) daYunSteps {
	isYang := int(nianGan)%2 == 1
	isMale := gender == ganzhi.Male
	forward := (isMale && isYang) || (!isMale && !isYang)

	birthTime := gt
	birthYear := birthTime.Year()
	// ComputeChartCore receives the month pillar already derived from the same
	// standard-time input. Recomputing JianYue here repeats the most expensive part
	// of Bazi projection without adding a second time scale.
	mi := (int(month.Zhi) + 9) % 12 // 0=寅月..11=丑月

	// The jie index in JieQiLongitudes for month mi is mi*2.
	jieIdx := mi * 2
	var targetJie time.Time
	var dir string
	longitudes := tianwen.JieQiLongitudes()
	if forward {
		nextIdx := ((mi + 1) % 12) * 2
		targetJie = tianwen.SolarTermTime(birthYear, longitudes[nextIdx])
		if !targetJie.After(birthTime) {
			targetJie = tianwen.SolarTermTime(birthYear+1, longitudes[nextIdx])
		}
		dir = DirShunPai
	} else {
		// 逆排：目标节 = 出生时间之前最近的节（可能在前一年）
		targetJie = tianwen.SolarTermTime(birthYear, longitudes[jieIdx])
		if targetJie.After(birthTime) {
			// 当前年的节在出生后 → 取前一年的同名节
			// 但若出生在年初（如立春前），前一节可能在上一年年末
			targetJie = tianwen.SolarTermTime(birthYear-1, longitudes[jieIdx])
			if targetJie.After(birthTime) {
				// 仍在其后（极端）：向前找更早的节
				targetJie = tianwen.SolarTermTime(birthYear-1, longitudes[(jieIdx+22)%24])
			}
		}
		dir = DirNiPai
	}

	// 起运精确换算（对齐 lunar Yun sect=1）：
	// dayDiff = 整天差（顺排=出生→下一节；逆排=上一节→出生，lunar Solar.subtract 纯日期差语义），
	// hourDiff = 节时辰 - 出生时辰（负则 +12 且 dayDiff--），
	// month = dayDiff*4 + floor(hourDiff*10/30)；day = hourDiff*10 - monthDiff*30；year = month/12。
	// 注：起运年/月/日按上述 lunar 公式（3 天 = 1 年，1 天 = 4 个月）；
	// startAge（虚岁）用真实时刻差 qe.Sub(qs)（含时分），与 dayDiff 的纯日期差语义不同。
	var qs, qe time.Time
	if forward {
		qs, qe = birthTime, targetJie
	} else {
		qs, qe = targetJie, birthTime
	}
	dayDiff := calendarDays(qs, qe)
	hourDiff := hourZhiIndex(qe) - hourZhiIndex(qs)
	if hourDiff < 0 {
		hourDiff += 12
		dayDiff--
	}
	monthDiff := hourDiff * 10 / 30
	totalM := dayDiff*4 + monthDiff
	startD := hourDiff*10 - monthDiff*30
	startY := totalM / 12
	startM := totalM % 12
	days := qe.Sub(qs).Hours() / 24
	startAge := int(days/3 + 0.5)

	// Generate 8 steps from month pillar.
	monthIdx := ganzhi.SixtyCycleIndex(month.Gan, month.Zhi)
	steps := make([]ganzhi.Zhu, 0, 9)
	for i := 1; i <= 9; i++ {
		var idx int
		if forward {
			idx = (monthIdx + i) % 60
		} else {
			idx = (monthIdx - i + 60) % 60
		}
		g := ganzhi.Gan((idx % 10) + 1)
		z := ganzhi.Zhi((idx % 12) + 1)
		steps = append(steps, ganzhi.Zhu{Gan: g, Zhi: z})
	}

	return daYunSteps{
		startAge:  startAge,
		startY:    startY,
		startM:    startM,
		startD:    startD,
		direction: dir,
		steps:     steps,
	}
}

// computeDaYun computes the labeled big fortune (大运) steps.
func computeDaYun(gt time.Time, bz ganzhi.Bazi, gender ganzhi.Gender) *DaYun {
	month, nianGan, riGan := bz.Yue, bz.Nian.Gan, bz.Ri.Gan
	bf := computeDaYunSteps(gt, month, nianGan, gender)
	// 起运公历日 = 出生日 + 出生后偏移（start_*_after，对齐 lunar Yun sect=1）。
	startDate := gt.AddDate(bf.startY, bf.startM, bf.startD)
	r := &DaYun{
		StartDate:       startDate.Format("2006-01-02"),
		StartYearAfter:  bf.startY,
		StartMonthAfter: bf.startM,
		StartDayAfter:   bf.startD,
		Direction:       bf.direction,
	}
	for i, step := range bf.steps {
		stepStart := startDate.AddDate(i*10, 0, 0)
		stepEnd := stepStart.AddDate(10, 0, -1) // 每步 10 年 − 1 天
		r.Steps = append(r.Steps, DaYunStep{
			Gan:       step.Gan,
			Zhi:       step.Zhi,
			StartDate: stepStart.Format("2006-01-02"),
			EndDate:   stepEnd.Format("2006-01-02"),
			StartYear: stepStart.Year(),
			EndYear:   stepEnd.Year(),
			Name:      ganzhi.GanName(step.Gan) + ganzhi.ZhiName(step.Zhi),
			Element:   ganzhi.GanWuxing(step.Gan),
			ShiShen:   ganzhi.ShiShenFromGan(riGan, step.Gan),
		})
	}
	return r
}

// natalHiddenStems projects the four branch hidden-stem lists once so every
// Da Yun root check reuses the same facts instead of re-reading the table.
type natalHiddenStemFact struct {
	Branch ganzhi.Zhi
	Stems  []ganzhi.Gan
}

func natalHiddenStems(bz ganzhi.Bazi) [4]natalHiddenStemFact {
	var result [4]natalHiddenStemFact
	for pillarIndex, pillar := range bz.Slice() {
		hidden := ganzhi.CangGanForZhi(pillar.Zhi)
		result[pillarIndex] = natalHiddenStemFact{
			Branch: pillar.Zhi,
			Stems:  make([]ganzhi.Gan, 0, 3),
		}
		if hidden.Main != nil {
			result[pillarIndex].Stems = append(result[pillarIndex].Stems, *hidden.Main)
		}
		if hidden.Mid != nil {
			result[pillarIndex].Stems = append(result[pillarIndex].Stems, *hidden.Mid)
		}
		if hidden.Minor != nil {
			result[pillarIndex].Stems = append(result[pillarIndex].Stems, *hidden.Minor)
		}
	}
	return result
}

func daYunRootRefs(step ganzhi.Zhu, natalHidden [4]natalHiddenStemFact) []DaYunRootRef {
	element := ganzhi.GanWuxing(step.Gan)
	refs := make([]DaYunRootRef, 0, 2)
	sitting := ganzhi.CangGanForZhi(step.Zhi)
	if sitting.Main != nil && ganzhi.GanWuxing(*sitting.Main) == element {
		refs = append(refs, DaYunRootRef{
			Source: "sitting_branch_main_qi",
			Stem:   ganzhi.GanName(*sitting.Main),
			Branch: ganzhi.ZhiName(step.Zhi),
		})
	}
	pillarNames := [4]string{"nian", "yue", "ri", "shi"}
	for pillarIndex, fact := range natalHidden {
		for _, stem := range fact.Stems {
			if stem != 0 && ganzhi.GanWuxing(stem) == element {
				refs = append(refs, DaYunRootRef{
					Source: "natal_hidden_stem",
					Pillar: pillarNames[pillarIndex],
					Stem:   ganzhi.GanName(stem),
					Branch: ganzhi.ZhiName(fact.Branch),
				})
			}
		}
	}
	return refs
}

// hourZhiIndex 时辰地支索引（子=0..亥=11；23:00–24:00 为晚子时）。
func hourZhiIndex(t time.Time) int {
	// 八字时辰按北京时间（+8）判定
	local := t.In(cstLocation)
	h := local.Hour()
	if h == 23 {
		return 0
	}
	return (h + 1) / 2 % 12
}

// calendarDays 纯日期差（忽略时刻，lunar Solar.subtract 语义）。
func calendarDays(a, b time.Time) int {
	// 统一按北京时间取日期（八字排盘基准）
	cst := cstLocation
	ay, am, ad := a.In(cst).Date()
	by, bm, bd := b.In(cst).Date()
	ta := time.Date(ay, am, ad, 0, 0, 0, 0, cst)
	tb := time.Date(by, bm, bd, 0, 0, 0, 0, cst)
	return int(tb.Sub(ta).Hours() / 24)
}
