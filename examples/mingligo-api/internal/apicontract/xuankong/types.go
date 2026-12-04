// Package xuankong owns Xuankong wire contracts for the MingliGo HTTP API.
package xuankong

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"

	"github.com/ml8s/mingligo/pkg/xuankong"
)

// MountainIndex is one of the twenty-four mountains.
type MountainIndex int

// ChartInput requests a Xuankong chart.
type ChartInput struct {
	StandardTime shared.StandardTime `json:"standard_time" jsonschema:"宅运起盘地标准日期时间（无 DST），RFC3339 带 offset。"`
	ZuoShan      MountainIndex       `json:"zuo_shan" jsonschema:"坐山，二十四山 index。"`
	XiangShan    MountainIndex       `json:"xiang_shan" jsonschema:"朝向；必须与坐山相对。"`
}

// LiunianInput requests a Xuankong annual series.
type LiunianInput struct {
	StandardTime shared.StandardTime `json:"standard_time" jsonschema:"流年选择地标准时间（无 DST），RFC3339 带 offset。"`
	ZuoShan      MountainIndex       `json:"zuo_shan" jsonschema:"坐山，二十四山 index。"`
	XiangShan    MountainIndex       `json:"xiang_shan" jsonschema:"朝向；必须与坐山相对。"`
	Count        *shared.SeriesCount `json:"count,omitempty" jsonschema:"连续查询年数。"`
}

// LiunianSeries is the annual fact series.
type LiunianSeries struct {
	LiuNian []xuankong.LiuNianOutputView `json:"liu_nian" jsonschema:"玄空流年数组，长度 = count。"`
}
