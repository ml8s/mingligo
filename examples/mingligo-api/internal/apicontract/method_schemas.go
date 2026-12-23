package apicontract

import (
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
	bazicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazi"
	citycontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/city"
	huanglicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/huangli"
	qimencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/qimen"
	tianwencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/tianwen"
	ziwicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ziwei"
	"github.com/ml8s/mingligo/pkg/bazhai"
	"github.com/ml8s/mingligo/pkg/bazi"
	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/xuankong"
	"github.com/ml8s/mingligo/pkg/ziwei"
)

// MethodSchema pairs one method with its resolved input/output validators.
type MethodSchema struct {
	Name   string          `json:"name"`
	Input  json.RawMessage `json:"input"`
	Output json.RawMessage `json:"output"`
}

func inSchema[T any](o *jsonschema.ForOptions) (json.RawMessage, error) { return inputSchemaFor[T](o) }
func outSchema[T any](o *jsonschema.ForOptions) (json.RawMessage, error) {
	return outputSchemaFor[T](o)
}

type schemaPair struct {
	input  func(*jsonschema.ForOptions) (json.RawMessage, error)
	output func(*jsonschema.ForOptions) (json.RawMessage, error)
}

var methodSchemaRegistry = []struct {
	name          string
	subjectOutput evidence.SubjectOutput
	pair          schemaPair
}{
	{"time_now", "", schemaPair{inSchema[TimeNowInput], outSchema[TimeNowOutput]}},
	{"subject_candidates", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return tianwencontract.CandidatesInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return tianwencontract.CandidatesOutputSchema() },
	}},
	{"city_info", "", schemaPair{
		input:  func(options *jsonschema.ForOptions) (json.RawMessage, error) { return inSchema[CityInfoInput](options) },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return citycontract.OutputSchema() },
	}},
	{"huangli_days", evidence.SubjectOutputHuangliDays, schemaPair{
		input: func(options *jsonschema.ForOptions) (json.RawMessage, error) {
			return inSchema[HuangliDaysInput](options)
		},
		output: func(options *jsonschema.ForOptions) (json.RawMessage, error) {
			return outputSchemaForWith[HuangliDaysOutput](options, huanglicontract.ConstrainDaysOutput)
		},
	}},
	{"bazi_chart", "", schemaPair{inSchema[BaziChartInput], outSchema[bazi.ChartView]}},
	{"bazi_bond", "", schemaPair{inSchema[BaziBondInput], outSchema[bazi.BondView]}},
	{"bazi_liunian", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiunianInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiunianOutputSchema() },
	}},
	{"bazi_liuyue", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiuyueInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiuyueOutputSchema() },
	}},
	{"bazi_liuri", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiuriInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiuriOutputSchema() },
	}},
	{"bazi_liushi", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiushiInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.LiushiOutputSchema() },
	}},
	{"bazi_xiaoyun", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.XiaoyunInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return bazicontract.XiaoyunOutputSchema() },
	}},
	{"bazhai_chart", evidence.SubjectOutputBazhaiChart, schemaPair{
		inSchema[BazhaiChartInput], outSchema[bazhai.MingGuaPanView],
	}},
	{"bazhai_layout", evidence.SubjectOutputBazhaiLayout, schemaPair{
		inSchema[BazhaiLayoutInput], outSchema[bazhai.MenZhuZaoView],
	}},
	{"xuankong_chart", evidence.SubjectOutputXuankongChart, schemaPair{
		inSchema[XuankongChartInput], outSchema[xuankong.ChartView],
	}},
	{"xuankong_liunian", evidence.SubjectOutputXuankongYear, schemaPair{
		inSchema[XuankongLiunianInput], outSchema[XuankongLiuNianSeries],
	}},
	{"liuyao_qigua", "", schemaPair{qiguaInputSchema, qiguaOutputSchema}},
	{"liuyao_chart", evidence.SubjectOutputLiuyaoChart, schemaPair{
		liuyaoChartInputSchema, liuyaoChartOutputSchema,
	}},
	{"ziwei_chart", evidence.SubjectOutputZiweiChart, schemaPair{
		inSchema[ZiweiChartInput], outSchema[ziwei.ChartView],
	}},
	{"ziwei_liunian", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiunianInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiunianOutputSchema() },
	}},
	{"ziwei_liuyue", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiuyueInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiuyueOutputSchema() },
	}},
	{"ziwei_liuri", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiuriInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiuriOutputSchema() },
	}},
	{"ziwei_liushi", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiushiInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.LiushiOutputSchema() },
	}},
	{"ziwei_xiaoxian", "", schemaPair{
		input:  func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.XiaoxianInputSchema() },
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) { return ziwicontract.XiaoxianOutputSchema() },
	}},
	{"ziwei_bond", "", schemaPair{inSchema[ZiweiBondInput], outSchema[ziwei.BondView]}},
	{"qimen_chart", evidence.SubjectOutputQimenChart, schemaPair{
		input: func(*jsonschema.ForOptions) (json.RawMessage, error) {
			return qimencontract.ChartInputSchema()
		},
		output: func(*jsonschema.ForOptions) (json.RawMessage, error) {
			return qimencontract.ChartOutputSchema()
		},
	}},
}

// MethodSchemas resolves the validator pair for every capability method.
func MethodSchemas() ([]MethodSchema, error) {
	opts, err := cachedSchemaOptions()
	if err != nil {
		return nil, err
	}
	out := make([]MethodSchema, 0, len(methodSchemaRegistry))
	for _, m := range methodSchemaRegistry {
		in, err := m.pair.input(opts)
		if err != nil {
			return nil, err
		}
		o, err := m.pair.output(opts)
		if err != nil {
			return nil, err
		}
		if m.subjectOutput != "" {
			o, err = constrainSubjectEvidence(o, m.subjectOutput)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, MethodSchema{Name: m.name, Input: in, Output: o})
	}
	return out, nil
}

// MethodNames returns the canonical capability method list.
func MethodNames() []string {
	out := make([]string, 0, len(methodSchemaRegistry))
	for _, m := range methodSchemaRegistry {
		out = append(out, m.name)
	}
	return out
}
