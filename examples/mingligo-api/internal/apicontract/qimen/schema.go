package qimen

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/qimen"
)

type scopeSchoolDingjuForm struct {
	Scope        ScopeName        `json:"scope" jsonschema:"时间层级。"`
	School       SchoolName       `json:"school" jsonschema:"盘式流派。"`
	DingjuMethod DingjuMethodName `json:"dingju_method" jsonschema:"定局法。"`
}

type scopeSchoolForm struct {
	Scope  ScopeName  `json:"scope" jsonschema:"时间层级。"`
	School SchoolName `json:"school" jsonschema:"盘式流派。"`
}

type quarterTenMethodForm struct {
	Scope       ScopeName       `json:"scope" jsonschema:"时间层级。"`
	School      SchoolName      `json:"school" jsonschema:"盘式流派。"`
	QuarterRule QuarterRuleName `json:"quarter_rule" jsonschema:"刻家规则。"`
}

type quarterTwelveMethodForm struct {
	Scope            ScopeName         `json:"scope" jsonschema:"时间层级。"`
	School           SchoolName        `json:"school" jsonschema:"盘式流派。"`
	QuarterRule      QuarterRuleName   `json:"quarter_rule" jsonschema:"刻家规则。"`
	BaseDingjuMethod *DingjuMethodName `json:"base_dingju_method,omitempty" jsonschema:"基准时家定局法；缺省为拆补。"`
	DunSource        *DunSourceName    `json:"dun_source,omitempty" jsonschema:"分遁口径；缺省为领域默认值。"`
	HourBoundary     *HourBoundaryName `json:"hour_boundary,omitempty" jsonschema:"时辰界；缺省为领域默认值。"`
}

type chartStandardForm struct {
	StandardTime shared.StandardTime  `json:"standard_time" jsonschema:"起局地标准时间。"`
	Longitude    shared.Longitude     `json:"longitude" jsonschema:"起局地经度。"`
	Method       MethodInput          `json:"method" jsonschema:"非金函玉镜奇门方法事实。"`
	YongShen     YongShenSymbols      `json:"yong_shen,omitempty" jsonschema:"用神符号组合。"`
	Subject      *shared.NatalSubject `json:"subject,omitempty" jsonschema:"可选命主；提供时用于年命。"`
}

type chartJinhanForm struct {
	StandardTime shared.StandardTime `json:"standard_time" jsonschema:"起局地标准时间。"`
	Longitude    shared.Longitude    `json:"longitude" jsonschema:"起局地经度。"`
	Method       scopeSchoolForm     `json:"method" jsonschema:"金函玉镜方法事实。"`
}

// ChartInputSchema returns the closed method-form request contract for the MingliGo HTTP API.
func ChartInputSchema() (json.RawMessage, error) {
	options := schemaOptions()
	standard, err := inputFormSchema[chartStandardForm](options)
	if err != nil {
		return nil, err
	}
	standard.Properties["longitude"].Minimum = floatPtr(-180)
	standard.Properties["longitude"].Maximum = floatPtr(180)
	method, err := methodFormsSchema(options)
	if err != nil {
		return nil, err
	}
	standard.Properties["method"] = method

	jinhan, err := inputFormSchema[chartJinhanForm](options)
	if err != nil {
		return nil, err
	}
	jinhan.Properties["longitude"].Minimum = floatPtr(-180)
	jinhan.Properties["longitude"].Maximum = floatPtr(180)
	jinhanMethod, err := methodFormSchema[scopeSchoolForm](options,
		map[string]string{"scope": "day", "school": "jinhan_yujing"}, nil, "",
	)
	if err != nil {
		return nil, err
	}
	jinhan.Properties["method"] = jinhanMethod

	return marshalSchema(map[string]any{
		"type":  "object",
		"oneOf": []*jsonschema.Schema{standard, jinhan},
	})
}

// ChartOutputSchema returns the standard/Jinhan output union for the MingliGo HTTP API.
func ChartOutputSchema() (json.RawMessage, error) {
	options := schemaOptions()
	standard, err := schemaFor[qimen.ChartView](options)
	if err != nil {
		return nil, fmt.Errorf("standard qimen output schema: %w", err)
	}
	jinhan, err := schemaFor[qimen.JinhanChartView](options)
	if err != nil {
		return nil, fmt.Errorf("jinhan qimen output schema: %w", err)
	}
	return marshalSchema(map[string]any{
		"type":  "object",
		"oneOf": []*jsonschema.Schema{standard, jinhan},
	})
}

func methodFormsSchema(options *jsonschema.ForOptions) (*jsonschema.Schema, error) {
	type branch struct {
		form      func() (*jsonschema.Schema, error)
		defaultOf string
	}
	builders := []branch{
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolDingjuForm](options,
					map[string]string{"scope": "hour", "school": "zhuanpan"},
					map[string][]string{"dingju_method": {"chaibu", "zhirun", "maoshan"}}, "",
				)
			},
			defaultOf: "dingju_method",
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolDingjuForm](options,
					map[string]string{"scope": "hour", "school": "luoshu_feipan"},
					map[string][]string{"dingju_method": {"chaibu", "zhirun"}}, "",
				)
			},
			defaultOf: "dingju_method",
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolForm](options,
					map[string]string{"scope": "hour", "school": "mingfa_feipan"}, nil, "",
				)
			},
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolDingjuForm](options,
					map[string]string{"scope": "day", "school": "zhuanpan"},
					map[string][]string{"dingju_method": {"chaibu", "zhirun"}}, "",
				)
			},
			defaultOf: "dingju_method",
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolDingjuForm](options,
					map[string]string{"scope": "day", "school": "luoshu_feipan"},
					map[string][]string{"dingju_method": {"chaibu", "zhirun"}}, "",
				)
			},
			defaultOf: "dingju_method",
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolForm](options,
					map[string]string{"scope": "month"},
					map[string][]string{"school": {"zhuanpan", "luoshu_feipan"}}, "",
				)
			},
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[scopeSchoolForm](options,
					map[string]string{"scope": "year"},
					map[string][]string{"school": {"zhuanpan", "luoshu_feipan"}}, "",
				)
			},
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[quarterTenMethodForm](options, map[string]string{
					"scope": "quarter", "school": "zhuanpan",
					"quarter_rule": "ten_minute_sanyuan",
				}, nil, "")
			},
		},
		{
			form: func() (*jsonschema.Schema, error) {
				return methodFormSchema[quarterTwelveMethodForm](options, map[string]string{
					"scope": "quarter", "school": "zhuanpan",
					"quarter_rule": "twelve_minute_ten_division",
				}, map[string][]string{"base_dingju_method": {"chaibu", "zhirun", "maoshan"}}, "")
			},
		},
	}

	forms := make([]*jsonschema.Schema, 0, len(builders))
	for _, item := range builders {
		form, err := item.form()
		if err != nil {
			return nil, err
		}
		if item.defaultOf != "" {
			setOptionalDefault(form, item.defaultOf, "chaibu")
		}
		forms = append(forms, form)
	}
	return &jsonschema.Schema{Type: "object", OneOf: forms}, nil
}

func methodFormSchema[T any](
	options *jsonschema.ForOptions,
	constants map[string]string,
	enums map[string][]string,
	defaultField string,
) (*jsonschema.Schema, error) {
	form, err := schemaFor[T](options)
	if err != nil {
		return nil, err
	}
	for field, value := range constants {
		setConst(form, field, value)
	}
	for field, values := range enums {
		setEnum(form, field, values...)
	}
	if defaultField != "" {
		setOptionalDefault(form, defaultField, "chaibu")
	}
	return form, nil
}

func schemaOptions() *jsonschema.ForOptions {
	stringSchema := func(values ...string) *jsonschema.Schema {
		enum := make([]any, 0, len(values))
		for _, value := range values {
			enum = append(enum, value)
		}
		return &jsonschema.Schema{Type: "string", Enum: enum}
	}
	return &jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[json.RawMessage]():     {},
		reflect.TypeFor[shared.StandardTime](): {Type: "string", Format: "date-time"},
		reflect.TypeFor[shared.Longitude](): {
			Type: "number", Minimum: floatPtr(-180), Maximum: floatPtr(180),
		},
		reflect.TypeFor[shared.GenderName](): stringSchema("male", "female"),
		reflect.TypeFor[ganzhi.Gan](): stringSchema(
			"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸",
		),
		reflect.TypeFor[ganzhi.Zhi](): stringSchema(
			"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥",
		),
		reflect.TypeFor[ganzhi.Wuxing]():    stringSchema("水", "土", "木", "金", "火"),
		reflect.TypeFor[ganzhi.WangShuai](): stringSchema("旺", "相", "休", "囚", "死"),
		reflect.TypeFor[ScopeName](): stringSchema(
			"day", "hour", "month", "quarter", "year",
		),
		reflect.TypeFor[SchoolName](): stringSchema(
			"jinhan_yujing", "luoshu_feipan", "mingfa_feipan", "zhuanpan",
		),
		reflect.TypeFor[DingjuMethodName](): stringSchema(
			"chaibu", "maoshan", "none", "zhirun",
		),
		reflect.TypeFor[QuarterRuleName](): stringSchema(
			"ten_minute_sanyuan", "twelve_minute_ten_division",
		),
		reflect.TypeFor[DunSourceName]():    stringSchema("hour_branch", "solar_term"),
		reflect.TypeFor[HourBoundaryName](): stringSchema("late_zi", "zi_zheng"),
		reflect.TypeFor[YongShenSymbols](): {
			Type: "array", Items: &jsonschema.Schema{Type: "string"},
			MinItems: intPtr(1), UniqueItems: true,
		},
		reflect.TypeFor[qimen.JinhanSpirit](): stringSchema(
			"diyao", "liuze", "wufu", "tiancao", "difu", "fengbo", "leigong",
			"yushi", "fengyun", "tangfu", "guoyin", "tianguan",
		),
		reflect.TypeFor[qimen.GongIndex](): {
			Type: "string", Enum: []any{
				"坎", "坤", "震", "巽", "中", "乾", "兑", "艮", "离",
			},
		},
		reflect.TypeFor[qimen.DoorIndex](): stringSchema(
			"中门", "休门", "生门", "伤门", "杜门", "景门", "死门", "惊门", "开门",
		),
		reflect.TypeFor[qimen.StarIndex](): stringSchema(
			"天蓬", "天芮", "天冲", "天辅", "天禽", "天心", "天柱", "天任", "天英",
		),
		reflect.TypeFor[qimen.DunSource]():    stringSchema("hour_branch", "solar_term"),
		reflect.TypeFor[qimen.HourBoundary](): stringSchema("late_zi", "zi_zheng"),
		reflect.TypeFor[qimen.PillarLevel]():  stringSchema("year", "month", "day", "hour"),
		reflect.TypeFor[qimen.ElementRelation](): stringSchema(
			"same", "generates", "controls", "generated_by", "controlled_by",
		),
		reflect.TypeFor[qimen.YingQiMatchKind](): stringSchema("same", "opposite"),
	}}
}

func schemaFor[T any](options *jsonschema.ForOptions) (*jsonschema.Schema, error) {
	return jsonschema.For[T](options)
}

func inputFormSchema[T any](options *jsonschema.ForOptions) (*jsonschema.Schema, error) {
	return schemaFor[T](options)
}

func setConst(root *jsonschema.Schema, field, value string) {
	if property, ok := root.Properties[field]; ok {
		constant := any(value)
		property.Const = &constant
		property.Enum = nil
	}
}

func setEnum(root *jsonschema.Schema, field string, values ...string) {
	property, ok := root.Properties[field]
	if !ok {
		return
	}
	enum := make([]any, 0, len(values))
	for _, value := range values {
		enum = append(enum, value)
	}
	property.Enum = enum
}

func setOptionalDefault(root *jsonschema.Schema, field, value string) {
	property, ok := root.Properties[field]
	if !ok {
		return
	}
	property.Default = json.RawMessage(`"` + value + `"`)
	kept := make([]string, 0, len(root.Required))
	for _, required := range root.Required {
		if required != field {
			kept = append(kept, required)
		}
	}
	if len(kept) == 0 {
		root.Required = nil
		return
	}
	root.Required = kept
}

func marshalSchema(value any) (json.RawMessage, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func floatPtr(value float64) *float64 { return &value }
func intPtr(value int) *int           { return &value }
