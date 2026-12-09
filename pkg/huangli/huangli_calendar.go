package huangli

import (
	"time"

	foundevidence "github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// --- Types ---

// riZhuInfo holds the gan-zhi for a single day.
type riZhuInfo struct {
	Gan   ganzhi.Gan `json:"gan"`
	Zhi   ganzhi.Zhi `json:"zhi"`
	NaYin string     `json:"na_yin"`
}

// --- In-memory config ---

// eventRule maps a life event to its suitable and forbidden jianchu gods.
type eventRule struct {
	Label     string
	Suitable  []JianChu
	Forbidden []JianChu
}

// provenance is the row/table-level evidence layer for jianchu rules.
type provenance struct {
	Sequence   foundevidence.Evidence `json:"sequence"`
	Suitable   foundevidence.Evidence `json:"suitable"`
	Forbidden  foundevidence.Evidence `json:"forbidden"`
	EventRules foundevidence.Evidence `json:"event_rules"`
}

// JianChuConfig holds the parsed jianchu (建除) calendar rules: sequences,
// suitable/forbidden activities and event-type rules.
type jianchuConfig struct {
	Sequence   []JianChu
	Suitable   map[JianChu][]string
	Forbidden  map[JianChu][]string
	EventRules map[string]eventRule
	Provenance provenance
}

// --- Engine Functions ---

// lookupRiZhu returns the gan-zhi and na-yin for a given date.
func lookupRiZhu(t time.Time) riZhuInfo {
	p := tianwen.RiZhu(time.Time(t))
	return riZhuInfo{Gan: p.Gan, Zhi: p.Zhi, NaYin: ganzhi.NayinLabel(p.Gan, p.Zhi)}
}

// lookupJianChu returns the JianChu (建除) god for a given date.
func lookupJianChu(t time.Time) JianChu {
	mp := yueZhuForDate(t)
	yueZhi := mp.Zhi

	dp := tianwen.RiZhu(time.Time(t))

	jianIdx := int(yueZhi) - 1
	dayIdx := int(dp.Zhi) - 1

	offset := (dayIdx - jianIdx + 12) % 12
	return jianChuCfg.Sequence[offset]
}

// yueZhuForDate returns the month pillar for a given date.
func yueZhuForDate(t time.Time) ganzhi.Zhu {
	return tianwen.YueZhu(time.Time(t))
}
