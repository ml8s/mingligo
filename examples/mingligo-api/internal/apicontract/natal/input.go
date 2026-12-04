// Package natal owns shared natal-subject input shapes used by natal
// domains such as Bazi and Ziwei.
package natal

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// SubjectSeriesInput is the canonical input for a natal series whose selector
// is already normalized local standard time and which needs no solar-time
// longitude correction.
type SubjectSeriesInput struct {
	Subject      shared.NatalSubject `json:"subject" jsonschema:"已归一化出生主体。"`
	StandardTime shared.StandardTime `json:"standard_time" jsonschema:"序列选择起点：local standard time，RFC3339 fixed offset。"`
	Count        *shared.SeriesCount `json:"count,omitempty" jsonschema:"连续序列数量；缺省为 1。"`
}

// LocatedSubjectSeriesInput adds longitude for true-solar-time correction.
type LocatedSubjectSeriesInput struct {
	SubjectSeriesInput
	Longitude shared.Longitude `json:"longitude" jsonschema:"地点经度（-180..180）；用于真太阳时校正。"`
}
