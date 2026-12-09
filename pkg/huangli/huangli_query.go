package huangli

import (
	"errors"
	"fmt"
	"slices"

	foundevidence "github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// ShiChenFortune is the per-时辰 黄道/建除 fact inside a day query result.
type ShiChenFortune struct {
	Zhi              string  `json:"zhi"`
	Time             string  `json:"clock_range"` // e.g. "23:00-01:00"
	HuangDaoName     string  `json:"huang_dao_name"`
	JianChu          JianChu `json:"jian_chu"`
	HuangDaoSuitable bool    `json:"huang_dao_suitable"`
}

// Day is the huangli query result for one day.
type Day struct {
	Date        string               `json:"date"`
	RiZhu       riZhuInfo            `json:"ri_zhu"`
	Wuxing      string               `json:"wuxing"`
	JianChu     JianChu              `json:"jian_chu"`
	HuangDao    huangDaoStar         `json:"huangdao"`
	XiShen      string               `json:"xi_shen"`
	CaiShen     string               `json:"cai_shen"`
	FuShen      string               `json:"fu_shen"`
	StemTaboo   string               `json:"gan_ji"`
	BranchTaboo string               `json:"zhi_ji"`
	Mansion     dayMansion           `json:"xiu"`
	JieQi       string               `json:"jie_qi"`
	JieQiDays   int                  `json:"jie_qi_days"`
	RenYuan     string               `json:"ren_yuan"`
	ShiChen     []ShiChenFortune     `json:"shi_chen,omitempty"`
	Event       string               `json:"event,omitempty"`
	EventLabel  string               `json:"event_label,omitempty"`
	Suitability string               `json:"suitability,omitempty"`
	EventReason string               `json:"event_reason,omitempty"`
	Provenance  []foundevidence.Fact `json:"evidence"`
}

// Month holds monthly huangli data.

func renYuanName(ry renYuanSiLing) string {
	if ry.Current == nil {
		return ""
	}
	return ry.Current.GanName
}

// QueryDate returns huangli info for a single civil date.

// ErrInvalidQuery marks malformed query calls, including more than one event
// selector passed to the variadic compatibility entry.
var ErrInvalidQuery = errors.New("invalid huangli query")

// QueryDate returns one-day 黄历 facts for a civil date. At most one event
// selector is accepted; a second selector is an input error, not an ignored
// argument.
func QueryDate(date tianwen.Date, event ...string) (Day, error) {
	if len(event) > 1 {
		return Day{}, fmt.Errorf("%w: expected 0 or 1 event, got %d", ErrInvalidQuery, len(event))
	}
	if err := tianwen.CheckSupportedTime(date.Time()); err != nil {
		return Day{}, err
	}
	if err := date.Validate(); err != nil {
		return Day{}, fmt.Errorf("huangli: %w", err)
	}
	if err := Load(); err != nil {
		return Day{}, err
	}
	t := date.Time()

	dpi := lookupRiZhu(t)
	yueZhi := yueZhuForDate(t).Zhi
	jq := computeJieQiDepth(t.Year(), int(t.Month()), t.Day())
	ry := computeRenYuanSiLingForDate(yueZhi, jq.DaysIn)

	entry := Day{
		Date:        date.String(),
		RiZhu:       dpi,
		JianChu:     lookupJianChu(t),
		HuangDao:    huangDaoForDay(yueZhi, dpi.Zhi),
		XiShen:      xiShenDirection(dpi.Gan),
		CaiShen:     caiShenDirection(dpi.Gan),
		FuShen:      fuShenDirection(dpi.Gan),
		StemTaboo:   pengZuGanTaboo(dpi.Gan),
		BranchTaboo: pengZuZhiTaboo(dpi.Zhi),
		Wuxing:      ganzhi.DecodeWuxing(ganzhi.ZhiWuxing(dpi.Zhi)),
		Mansion:     mansionForDay(ganzhi.Zhu{Gan: dpi.Gan, Zhi: dpi.Zhi}),
		JieQi:       jq.TermName,
		JieQiDays:   jq.DaysIn,
		RenYuan:     renYuanName(ry),
	}

	entry.ShiChen = computeShiChen(dpi.Zhi, yueZhi, entry.JianChu)
	provenance, err := evidenceFacts(
		"huangli.jianchu_sequence", "huangli.jianchu_events", "huangli.huangdao_stars",
		"huangli.huangdao_start", "huangli.xi_shen_direction",
		"huangli.cai_shen_direction", "huangli.fu_shen_direction", "huangli.peng_zu",
		"huangli.mansions", "huangli.shi_chen",
	)
	if err != nil {
		return Day{}, err
	}
	entry.Provenance = provenance
	if len(event) > 0 {
		var err error
		entry, err = withEventRule(entry, event[0])
		if err != nil {
			return Day{}, err
		}
	}

	return entry, nil
}

func withEventRule(entry Day, event string) (Day, error) {
	if event == "" {
		entry.Suitability = "未指定"
		entry.EventReason = "未指定事项，仅列黄历事实。"
		return entry, nil
	}
	rule, ok := jianChuCfg.EventRules[event]
	if !ok {
		return Day{}, fmt.Errorf("huangli: unknown event %q", event)
	}
	entry.Event = event
	entry.EventLabel = rule.Label
	switch {
	case containsJianChu(rule.Suitable, entry.JianChu):
		entry.Suitability = "宜"
		entry.EventReason = "产品投影：建除「" + decodeJianChu(entry.JianChu) + "」适合" + rule.Label + "。"
	case containsJianChu(rule.Forbidden, entry.JianChu):
		entry.Suitability = "忌"
		entry.EventReason = "产品投影：建除「" + decodeJianChu(entry.JianChu) + "」忌" + rule.Label + "。"
	default:
		entry.Suitability = "两可"
		entry.EventReason = "产品投影：建除「" + decodeJianChu(entry.JianChu) + "」无明确适配或冲突。"
	}
	return entry, nil
}

func containsJianChu(values []JianChu, target JianChu) bool {
	return slices.Contains(values, target)
}
