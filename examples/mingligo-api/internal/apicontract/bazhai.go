// Package apicontract owns the MingliGo HTTP API wire contracts: one
// projection of the domain core's facts per capability.
package apicontract

import (
	"context"
	"fmt"

	bazhaicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazhai"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/bazhai"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

// BazhaiSubjectInput is the shared natal subject of the bazhai capabilities.
type (
	// BazhaiSubjectInput is the shared natal subject of the bazhai capabilities.
	BazhaiSubjectInput = bazhaicontract.SubjectInput
	// BazhaiChartInput is the request input of the bazhai_chart capability.
	BazhaiChartInput = bazhaicontract.ChartInput
	// BazhaiLayoutInput is the request input of the bazhai_layout capability.
	BazhaiLayoutInput = bazhaicontract.LayoutInput
	// EightGuaName is the 八卦 name wire type.
	EightGuaName = bazhaicontract.EightGuaName
)

// BazhaiChart returns the domain-aggregated Bazhai chart view.
func BazhaiChart(_ context.Context, input BazhaiChartInput) (bazhai.MingGuaPanView, error) {
	standard, _, err := shared.ParseStandardTime(input.Subject.StandardTime)
	if err != nil {
		return bazhai.MingGuaPanView{}, fmt.Errorf("bazhai.chart: %w", err)
	}
	gender, err := ganzhi.EncodeGender(string(input.Subject.Gender))
	if err != nil {
		return bazhai.MingGuaPanView{}, fmt.Errorf("bazhai.chart: %w", err)
	}
	chart, err := bazhai.ComputeChart(standard, gender)
	if err != nil {
		return bazhai.MingGuaPanView{}, fmt.Errorf("bazhai.chart: %w", err)
	}
	return chart.View(), nil
}

// BazhaiLayout returns the 门主灶 judgment view for one dwelling.
func BazhaiLayout(_ context.Context, input BazhaiLayoutInput) (bazhai.MenZhuZaoView, error) {
	mingGua, ok1 := luoshu.EncodeTrigram(string(input.MingGua))
	doorGua, ok2 := luoshu.EncodeTrigram(string(input.DoorGua))
	masterGua, ok3 := luoshu.EncodeTrigram(string(input.MasterGua))
	stoveGua, ok4 := luoshu.EncodeTrigram(string(input.StoveGua))
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return bazhai.MenZhuZaoView{}, fmt.Errorf("bazhai.layout: invalid trigram input")
	}
	layout, err := bazhai.ComputeLayout(mingGua, doorGua, masterGua, stoveGua)
	if err != nil {
		return bazhai.MenZhuZaoView{}, err
	}
	return layout.View(), nil
}
