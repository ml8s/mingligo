// Package huangli owns Huangli wire contracts for the MingliGo HTTP API.
package huangli

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"

	"github.com/ml8s/mingligo/pkg/huangli"
)

// Event is an optional life-event key used to annotate date facts.
type Event string

// Count is the number of requested almanac dates.
type Count int

// DaysInput selects a contiguous date range and optional life event.
type DaysInput struct {
	Event        Event               `json:"event" jsonschema:"事项类型。"`
	StandardTime shared.StandardTime `json:"standard_time" jsonschema:"查询起始日标准时间（无 DST），RFC3339 带 offset。"`
	Count        Count               `json:"count" jsonschema:"黄历查询天数，最多30。"`
}

// DaysOutput returns almanac facts for consecutive dates.
type DaysOutput struct {
	Days []huangli.DayView `json:"days" jsonschema:"逐日黄历视图数组，长度 = count。"`
}
