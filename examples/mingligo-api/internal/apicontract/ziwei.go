package apicontract

import (
	"context"
	"fmt"
	"time"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	ziwicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ziwei"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/ziwei"
)

func ziweiChart(subject shared.NatalSubject) (ziwei.Chart, error) {
	at, _, err := shared.ParseStandardTime(subject.StandardTime)
	if err != nil {
		return ziwei.Chart{}, fmt.Errorf("subject.standard_time: %w", err)
	}
	gender, err := ganzhi.EncodeGender(string(subject.Gender))
	if err != nil {
		return ziwei.Chart{}, fmt.Errorf("subject.gender: %w", err)
	}
	return ziwei.ComputeChart(at, float64(subject.Longitude), gender)
}

// ZiweiChart computes the canonical, domain-aggregated twelve-palace chart view.
func ZiweiChart(_ context.Context, input ZiweiChartInput) (ziwei.ChartView, error) {
	chart, err := ziweiChart(input.Subject)
	if err != nil {
		return ziwei.ChartView{}, fmt.Errorf("ziwei.chart: %w", err)
	}
	view, err := chart.View()
	if err != nil {
		return ziwei.ChartView{}, fmt.Errorf("ziwei.chart: %w", err)
	}
	return view, nil
}

// ZiweiLiunian is the atomic liu-nian domain capability.
func ZiweiLiunian(_ context.Context, input ziwicontract.LiunianInput) (ziwicontract.LiunianOutput, error) {
	chart, at, loc, count, err := ziweiSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return ziwicontract.LiunianOutput{}, fmt.Errorf("ziwei.liunian: %w", err)
	}
	items, err := ziwei.ComputeLiuNianSeries(chart.FlowContext(), at, loc, count)
	if err != nil {
		return ziwicontract.LiunianOutput{}, fmt.Errorf("ziwei.liunian: %w", err)
	}
	out := ziwicontract.LiunianOutput{LiuNian: make([]ziwei.LiuNianOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuNian = append(out.LiuNian, item.View())
	}
	return out, nil
}

// ZiweiLiuyue is the atomic liu-yue domain capability.
func ZiweiLiuyue(_ context.Context, input ziwicontract.LiuyueInput) (ziwicontract.LiuyueOutput, error) {
	chart, at, loc, count, err := ziweiSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return ziwicontract.LiuyueOutput{}, fmt.Errorf("ziwei.liuyue: %w", err)
	}
	items, err := ziwei.ComputeLiuYueSeries(chart.FlowContext(), at, loc, count)
	if err != nil {
		return ziwicontract.LiuyueOutput{}, fmt.Errorf("ziwei.liuyue: %w", err)
	}
	out := ziwicontract.LiuyueOutput{LiuYue: make([]ziwei.LiuYueOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuYue = append(out.LiuYue, item.View())
	}
	return out, nil
}

// ZiweiLiuri is the atomic liu-ri domain capability.
func ZiweiLiuri(_ context.Context, input ziwicontract.LiuriInput) (ziwicontract.LiuriOutput, error) {
	chart, at, loc, count, err := ziweiSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return ziwicontract.LiuriOutput{}, fmt.Errorf("ziwei.liuri: %w", err)
	}
	items, err := ziwei.ComputeLiuRiSeries(chart.FlowContext(), at, loc, count)
	if err != nil {
		return ziwicontract.LiuriOutput{}, fmt.Errorf("ziwei.liuri: %w", err)
	}
	out := ziwicontract.LiuriOutput{LiuRi: make([]ziwei.LiuRiOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuRi = append(out.LiuRi, item.View())
	}
	return out, nil
}

// ZiweiLiushi is the atomic liu-shi domain capability.
func ZiweiLiushi(_ context.Context, input ziwicontract.LiushiInput) (ziwicontract.LiushiOutput, error) {
	chart, at, loc, count, err := ziweiSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return ziwicontract.LiushiOutput{}, fmt.Errorf("ziwei.liushi: %w", err)
	}
	items, err := ziwei.ComputeLiuShiSeries(chart.FlowContext(), at, loc, float64(input.Longitude), count)
	if err != nil {
		return ziwicontract.LiushiOutput{}, fmt.Errorf("ziwei.liushi: %w", err)
	}
	out := ziwicontract.LiushiOutput{LiuShi: make([]ziwei.LiuShiOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuShi = append(out.LiuShi, item.View())
	}
	return out, nil
}

// ZiweiXiaoxian is the atomic xiao-xian domain capability.
func ZiweiXiaoxian(_ context.Context, input ziwicontract.XiaoxianInput) (ziwicontract.XiaoxianOutput, error) {
	chart, at, loc, count, err := ziweiSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return ziwicontract.XiaoxianOutput{}, fmt.Errorf("ziwei.xiaoxian: %w", err)
	}
	items, err := ziwei.ComputeXiaoXianSeries(chart.FlowContext(), at, loc, count)
	if err != nil {
		return ziwicontract.XiaoxianOutput{}, fmt.Errorf("ziwei.xiaoxian: %w", err)
	}
	out := ziwicontract.XiaoxianOutput{XiaoXian: make([]ziwei.XiaoXianOutputView, 0, len(items))}
	for _, item := range items {
		out.XiaoXian = append(out.XiaoXian, item.View())
	}
	return out, nil
}

func ziweiSeriesInput(
	subject shared.NatalSubject,
	standardTime shared.StandardTime,
	count *shared.SeriesCount,
) (ziwei.Chart, time.Time, *time.Location, int, error) {
	chart, err := ziweiChart(subject)
	if err != nil {
		return ziwei.Chart{}, time.Time{}, nil, 0, err
	}
	at, loc, err := shared.ParseStandardTime(standardTime)
	if err != nil {
		return ziwei.Chart{}, time.Time{}, nil, 0, err
	}
	return chart, at, loc, shared.SeriesCountValue(count), nil
}

// ZiweiBond returns raw cross-chart facts for two charts.
func ZiweiBond(_ context.Context, input ZiweiBondInput) (ziwei.BondView, error) {
	chartA, err := ziweiChart(input.A.Subject)
	if err != nil {
		return ziwei.BondView{}, fmt.Errorf("ziwei.bond: chart a: %w", err)
	}
	chartB, err := ziweiChart(input.B.Subject)
	if err != nil {
		return ziwei.BondView{}, fmt.Errorf("ziwei.bond: chart b: %w", err)
	}
	bond, err := ziwei.ComputeBond(chartA.BondSideFacts(), chartB.BondSideFacts())
	if err != nil {
		return ziwei.BondView{}, fmt.Errorf("ziwei.bond: %w", err)
	}
	return bond.View(), nil
}
