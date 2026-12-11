// Package tianwen owns subject_candidates wire contracts for the MingliGo HTTP API.
package tianwen

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// CalendarKind selects the recorded-date calendar system.
type CalendarKind string

// LunarDate is a lunar calendar date, including its leap-month marker.
type LunarDate struct {
	Year  int  `json:"year" jsonschema:"农历年（1900-2100）。"`
	Month int  `json:"month" jsonschema:"农历月（1-12）。"`
	Day   int  `json:"day" jsonschema:"农历日（1-30）。"`
	Leap  bool `json:"leap,omitempty" jsonschema:"是否闰月。"`
}

// TimeRange is a same-day civil time range.
type TimeRange struct {
	Start string `json:"start" jsonschema:"区间起点 HH:MM（含）。"`
	End   string `json:"end" jsonschema:"区间终点 HH:MM（不含）。"`
}

// LongitudeRange is the east-west span of the recorded place.
type LongitudeRange struct {
	West shared.Longitude `json:"west" jsonschema:"地点西界经度（-180..180）。"`
	East shared.Longitude `json:"east" jsonschema:"地点东界经度（-180..180）。"`
}

// CandidatesInput is a time-fact normalization request. Exactly one of
// recorded_time / recorded_shichen / recorded_time_range must be provided;
// recorded_date or recorded_lunar supplies the day.
type CandidatesInput struct {
	CalendarKind   CalendarKind      `json:"calendar_kind,omitempty" jsonschema:"壁钟形态必填：solar 或 lunar。"`
	RecordedDate   string            `json:"recorded_date,omitempty" jsonschema:"公历日期 YYYY-MM-DD（calendar 为 solar 时必填）。"`
	RecordedLunar  *LunarDate        `json:"recorded_lunar,omitempty" jsonschema:"农历日期（calendar 为 lunar 时必填，含闰月标记 leap）。"`
	RecordTimezone string            `json:"record_timezone,omitempty" jsonschema:"记录时间所在时区（IANA）；壁钟/农历形态必填。"`
	Longitude      shared.Longitude  `json:"longitude" jsonschema:"地点经度（-180..180）；真太阳时换算必需。"`
	SubjectGender  shared.GenderName `json:"subject_gender" jsonschema:"性别。"`

	LongitudeRange *LongitudeRange `json:"longitude_range,omitempty" jsonschema:"地点行政范围（东西经度）；可选，用于边界不确定性。"`

	RecordedTime      string     `json:"recorded_time,omitempty" jsonschema:"当地壁钟时间 HH:MM 或 HH:MM:SS（分钟/秒精度）；与 recorded_shichen/recorded_time_range 二选一；recorded_date/recorded_lunar 提供日期。"`
	RecordedShichen   string     `json:"recorded_shichen,omitempty" jsonschema:"已知时辰（真太阳时基，2 小时）；与 recorded_time/recorded_time_range 二选一。"`
	RecordedTimeRange *TimeRange `json:"recorded_time_range,omitempty" jsonschema:"同日民用时间区间；与 recorded_time/recorded_shichen 二选一。"`
}

// DateTimeForm is the closed solar wall-clock request branch.
type DateTimeForm struct {
	CalendarKind   CalendarKind      `json:"calendar_kind" jsonschema:"壁钟日期口径：solar 或 lunar。"`
	RecordedDate   string            `json:"recorded_date" jsonschema:"公历日期 YYYY-MM-DD。"`
	RecordedTime   string            `json:"recorded_time" jsonschema:"当地壁钟时间 HH:MM 或 HH:MM:SS（分钟/秒精度）。"`
	RecordTimezone string            `json:"record_timezone" jsonschema:"记录时间所在时区（IANA）。"`
	Longitude      shared.Longitude  `json:"longitude" jsonschema:"地点经度（-180..180）。"`
	SubjectGender  shared.GenderName `json:"subject_gender" jsonschema:"性别。"`
	LongitudeRange *LongitudeRange   `json:"longitude_range,omitempty" jsonschema:"地点行政范围（东西经度）；可选。"`
}

// LunarForm is the closed lunar wall-clock request branch.
type LunarForm struct {
	CalendarKind   CalendarKind      `json:"calendar_kind" jsonschema:"壁钟日期口径：solar 或 lunar。"`
	RecordedLunar  *LunarDate        `json:"recorded_lunar" jsonschema:"农历日期（含闰月标记 leap）。"`
	RecordedTime   string            `json:"recorded_time" jsonschema:"当地壁钟时间 HH:MM 或 HH:MM:SS。"`
	RecordTimezone string            `json:"record_timezone" jsonschema:"记录时间所在时区（IANA）。"`
	Longitude      shared.Longitude  `json:"longitude" jsonschema:"地点经度（-180..180）。"`
	SubjectGender  shared.GenderName `json:"subject_gender" jsonschema:"性别。"`
	LongitudeRange *LongitudeRange   `json:"longitude_range,omitempty" jsonschema:"地点行政范围（东西经度）；可选。"`
}

// ShichenForm is the closed solar shichen request branch.
type ShichenForm struct {
	CalendarKind    CalendarKind      `json:"calendar_kind" jsonschema:"壁钟日期口径：solar 或 lunar。"`
	RecordedDate    string            `json:"recorded_date" jsonschema:"公历日期 YYYY-MM-DD。"`
	RecordedShichen string            `json:"recorded_shichen" jsonschema:"已知时辰（真太阳时基，2 小时）。"`
	RecordTimezone  string            `json:"record_timezone" jsonschema:"记录时间所在时区（IANA）。"`
	Longitude       shared.Longitude  `json:"longitude" jsonschema:"地点经度（-180..180）。"`
	SubjectGender   shared.GenderName `json:"subject_gender" jsonschema:"性别。"`
	LongitudeRange  *LongitudeRange   `json:"longitude_range,omitempty" jsonschema:"地点行政范围（东西经度）；可选。"`
}

// RangeForm is the closed solar civil-time-range request branch.
type RangeForm struct {
	CalendarKind      CalendarKind      `json:"calendar_kind" jsonschema:"壁钟日期口径：solar 或 lunar。"`
	RecordedDate      string            `json:"recorded_date" jsonschema:"公历日期 YYYY-MM-DD。"`
	RecordedTimeRange *TimeRange        `json:"recorded_time_range" jsonschema:"同日民用时间区间。"`
	RecordTimezone    string            `json:"record_timezone" jsonschema:"记录时间所在时区（IANA）。"`
	Longitude         shared.Longitude  `json:"longitude" jsonschema:"地点经度（-180..180）。"`
	SubjectGender     shared.GenderName `json:"subject_gender" jsonschema:"性别。"`
	LongitudeRange    *LongitudeRange   `json:"longitude_range,omitempty" jsonschema:"地点行政范围（东西经度）；可选。"`
}

// CandidateOutput is one possible natal subject.
//
// StandardTime is local standard time (fixed offset, no DST), not true solar
// time. Longitude remains explicit for domain-specific solar corrections.
type CandidateOutput struct {
	Subject shared.NatalSubject     `json:"subject" jsonschema:"候选 canonical 出生主体；用户确认后可原样用于下游 subject 参数，客户端也可用明确事实组装等价 subject。"`
	Reasons []tianwen.ResolveReason `json:"reasons" jsonschema:"候选原因；input 候选恒定存在。"`
}

// CandidatesOutput is the candidate set for one natal subject.
type CandidatesOutput struct {
	Candidates []CandidateOutput `json:"candidates" jsonschema:"候选列表：永远包含一个 input 候选；其余为边界派生。"`
}

// ResolveInput converts the canonical wire contract to its domain operation
// input. Gender is validated separately so callers keep their own operation
// prefix in error messages.
func (input CandidatesInput) ResolveInput() tianwen.ResolveInput {
	resolved := tianwen.ResolveInput{
		Calendar:  string(input.CalendarKind),
		Date:      input.RecordedDate,
		Timezone:  input.RecordTimezone,
		Longitude: float64(input.Longitude),
		Time:      input.RecordedTime,
		Shichen:   input.RecordedShichen,
	}
	if input.RecordedLunar != nil {
		resolved.Lunar = tianwen.LunarDate{
			Year:  input.RecordedLunar.Year,
			Month: input.RecordedLunar.Month,
			Day:   input.RecordedLunar.Day,
			Leap:  input.RecordedLunar.Leap,
		}
	}
	if input.RecordedTimeRange != nil {
		resolved.Range = &tianwen.ResolveRange{
			Start: input.RecordedTimeRange.Start,
			End:   input.RecordedTimeRange.End,
		}
	}
	if input.LongitudeRange != nil {
		resolved.LongitudeRange = &tianwen.LongitudeRange{
			West: float64(input.LongitudeRange.West),
			East: float64(input.LongitudeRange.East),
		}
	}
	return resolved
}

// NewCandidatesOutput converts the domain operation result to the canonical
// wire contract using the caller's unchanged subject facts.
func NewCandidatesOutput(input CandidatesInput, result tianwen.ResolveResult) CandidatesOutput {
	candidates := make([]CandidateOutput, 0, len(result.Candidates))
	for _, candidate := range result.Candidates {
		candidates = append(candidates, CandidateOutput{
			Subject: shared.NatalSubject{
				StandardTime: shared.StandardTimeValue(candidate.StandardTime),
				Longitude:    input.Longitude,
				Gender:       input.SubjectGender,
			},
			Reasons: candidate.Reasons,
		})
	}
	return CandidatesOutput{Candidates: candidates}
}

// CandidatesInputSchema returns the closed request contract for the MingliGo HTTP API. The four branches are mutually exclusive by their time-fact fields.
func CandidatesInputSchema() (json.RawMessage, error) {
	options := subjectSchemaOptions()
	builders := []struct {
		constant string
		title    string
		schema   func() (*jsonschema.Schema, error)
	}{
		{"solar", "solar_wall_clock", func() (*jsonschema.Schema, error) {
			return schemaFor[DateTimeForm](options)
		}},
		{"lunar", "lunar_wall_clock", func() (*jsonschema.Schema, error) {
			return schemaFor[LunarForm](options)
		}},
		{"solar", "solar_shichen", func() (*jsonschema.Schema, error) {
			return schemaFor[ShichenForm](options)
		}},
		{"solar", "solar_time_range", func() (*jsonschema.Schema, error) {
			return schemaFor[RangeForm](options)
		}},
	}

	forms := make([]json.RawMessage, 0, len(builders))
	for _, builder := range builders {
		schema, err := builder.schema()
		if err != nil {
			return nil, err
		}
		if err := setCalendarConst(schema, builder.constant); err != nil {
			return nil, err
		}
		schema.Title = builder.title
		schema.Description = branchDescriptions[builder.title]
		raw, err := schema.MarshalJSON()
		if err != nil {
			return nil, fmt.Errorf("marshal subject_candidates branch schema: %w", err)
		}
		forms = append(forms, raw)
	}
	document := map[string]any{"type": "object", "oneOf": forms}
	raw, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("marshal subject_candidates input schema: %w", err)
	}
	return raw, nil
}

// CandidatesOutputSchema returns the canonical output contract for the MingliGo HTTP API.
func CandidatesOutputSchema() (json.RawMessage, error) {
	schema, err := schemaFor[CandidatesOutput](subjectSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("subject_candidates output schema: %w", err)
	}
	candidates, ok := schema.Properties["candidates"]
	if !ok {
		return nil, fmt.Errorf("subject_candidates output schema has no Candidates property")
	}
	candidates.Type = "array"
	candidates.Types = nil
	candidates.MinItems = intPtr(1)
	schema.Properties["candidates"] = candidates
	raw, err := schema.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal subject_candidates output schema: %w", err)
	}
	return raw, nil
}

func intPtr(value int) *int { return &value }

var branchDescriptions = map[string]string{
	"solar_wall_clock": "公历日期 + 当地壁钟精确时间。",
	"lunar_wall_clock": "农历日期 + 当地壁钟精确时间。",
	"solar_shichen":    "公历日期 + 已知时辰。",
	"solar_time_range": "公历日期 + 同日民用时间区间。",
}

func subjectSchemaOptions() *jsonschema.ForOptions {
	return &jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[CalendarKind](): {
			Type: "string", Enum: []any{"solar", "lunar"},
		},
		reflect.TypeFor[shared.StandardTime](): shared.StandardTimeSchema(),
		reflect.TypeFor[shared.Longitude](): {
			Type:    "number",
			Minimum: floatPtr(-180),
			Maximum: floatPtr(180),
		},
		reflect.TypeFor[shared.GenderName](): {
			Type: "string", Enum: []any{"male", "female"},
		},
	}}
}

func schemaFor[T any](options *jsonschema.ForOptions) (*jsonschema.Schema, error) {
	return jsonschema.For[T](options)
}

func setCalendarConst(root *jsonschema.Schema, value string) error {
	property, ok := root.Properties["calendar_kind"]
	if !ok {
		return fmt.Errorf("subject_candidates schema has no calendar_kind property")
	}
	constant := any(value)
	property.Const = &constant
	property.Enum = nil
	return nil
}

func floatPtr(value float64) *float64 { return &value }
