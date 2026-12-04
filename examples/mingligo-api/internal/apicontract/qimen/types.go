// Package qimen owns Qimen wire contracts for the MingliGo HTTP API.
package qimen

import (
	"encoding/json"
	"fmt"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/qimen"
)

// ScopeName is the canonical wire encoding for a Qimen time scope.
type ScopeName string

// SchoolName is the canonical wire encoding for a Qimen school.
type SchoolName string

// DingjuMethodName is the canonical wire encoding for a dingju method.
type DingjuMethodName string

// QuarterRuleName is the canonical wire encoding for a quarter rule.
type QuarterRuleName string

// DunSourceName is the canonical wire encoding for a dun source.
type DunSourceName string

// HourBoundaryName is the canonical wire encoding for an hour boundary.
type HourBoundaryName string

// YongShenSymbols is the 用神 symbol combination accepted by qimen.chart.
type YongShenSymbols []string

// MethodInput is the closed method fact consumed by qimen.chart.
type MethodInput struct {
	Scope            ScopeName        `json:"scope" jsonschema:"时间层级；与 school 及定局/刻家参数共同构成一个方法分支。"`
	School           SchoolName       `json:"school" jsonschema:"盘式流派；与 scope 组合决定可用参数。"`
	DingjuMethod     DingjuMethodName `json:"dingju_method,omitempty" jsonschema:"定局法；仅 hour/day 分支携带。"`
	QuarterRule      QuarterRuleName  `json:"quarter_rule,omitempty" jsonschema:"刻家规则；仅 quarter 分支携带。"`
	BaseDingjuMethod DingjuMethodName `json:"base_dingju_method,omitempty" jsonschema:"基准时家定局法；仅十二分钟十分局分支携带。"`
	DunSource        DunSourceName    `json:"dun_source,omitempty" jsonschema:"分遁口径；仅十二分钟十分局分支携带。"`
	HourBoundary     HourBoundaryName `json:"hour_boundary,omitempty" jsonschema:"时辰界；仅十二分钟十分局分支携带。"`
}

// ChartInput takes the Qimen event, a closed method object, and optional
// chart-analysis facts.
type ChartInput struct {
	StandardTime shared.StandardTime  `json:"standard_time" jsonschema:"起局地标准时间（无 DST），RFC3339 带 offset；节气换局/置闰按此时刻判定。"`
	Longitude    shared.Longitude     `json:"longitude" jsonschema:"起局地经度（-180..180）；真太阳时校正用于时柱与分钟分法。"`
	Method       MethodInput          `json:"method" jsonschema:"奇门方法事实；scope、盘式流派和条件参数按目录组合传入。"`
	YongShen     YongShenSymbols      `json:"yong_shen,omitempty" jsonschema:"用神符号组合；甲不露盘，不能作为独立符号"`
	Subject      *shared.NatalSubject `json:"subject,omitempty" jsonschema:"可选命主；提供时用于年命。"`
}

// ChartOutput is the typed union for the two Qimen schools. MarshalJSON
// preserves the direct standard/Jinhan wire faces.
type ChartOutput struct {
	Standard *qimen.ChartView       `json:"-"`
	Jinhan   *qimen.JinhanChartView `json:"-"`
}

// MarshalJSON publishes the selected school without introducing a wrapper key.
func (output ChartOutput) MarshalJSON() ([]byte, error) {
	switch {
	case output.Standard != nil:
		return json.Marshal(output.Standard)
	case output.Jinhan != nil:
		return json.Marshal(output.Jinhan)
	default:
		return nil, fmt.Errorf("qimen chart output is empty")
	}
}

// UnmarshalJSON selects the school from the published method fact.
func (output *ChartOutput) UnmarshalJSON(data []byte) error {
	var method struct {
		Method struct {
			School SchoolName `json:"school"`
		} `json:"pai_pan_fang_fa"`
	}
	if err := json.Unmarshal(data, &method); err != nil {
		return err
	}
	if method.Method.School == "jinhan_yujing" {
		return json.Unmarshal(data, &output.Jinhan)
	}
	return json.Unmarshal(data, &output.Standard)
}
