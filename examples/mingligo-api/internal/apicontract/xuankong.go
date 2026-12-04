package apicontract

import (
	"context"
	"fmt"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	xuankongcontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/xuankong"
	"github.com/ml8s/mingligo/pkg/xuankong"
)

// XuankongChartInput is the request input of the xuankong_chart capability;
// XuankongLiunianInput, XuankongLiuNianSeries, and MountainIndex follow.
type (
	XuankongChartInput = xuankongcontract.ChartInput
	// XuankongLiunianInput is the request input of the xuankong_liunian capability.
	XuankongLiunianInput = xuankongcontract.LiunianInput
	// XuankongLiuNianSeries is the flow-year series view type.
	XuankongLiuNianSeries = xuankongcontract.LiunianSeries
	// XuankongMountainIndex is the 0-23 坐山/朝向 index.
	XuankongMountainIndex = xuankongcontract.MountainIndex
	// MountainIndex is the generic 0-23 mountain index alias.
	MountainIndex = xuankongcontract.MountainIndex
)

// XuankongChartCompute returns the domain-aggregated 玄空 chart view.
// XuankongChartInput is the request input of the xuankongchart capability.
func XuankongChartCompute(_ context.Context, input XuankongChartInput) (xuankong.ChartView, error) {
	at, _, err := shared.ParseStandardTime(input.StandardTime)
	if err != nil {
		return xuankong.ChartView{}, fmt.Errorf("xuankong.chart: %w", err)
	}
	chart, err := xuankong.ComputeChart(at, int(input.ZuoShan), int(input.XiangShan))
	if err != nil {
		return xuankong.ChartView{}, fmt.Errorf("xuankong.chart: %w", err)
	}
	return chart.View(), nil
}

// XuankongLiunian returns the 玄空 flow-year output view.
func XuankongLiunian(_ context.Context, input XuankongLiunianInput) (XuankongLiuNianSeries, error) {
	at, loc, err := shared.ParseStandardTime(input.StandardTime)
	if err != nil {
		return XuankongLiuNianSeries{}, fmt.Errorf("xuankong.liunian: %w", err)
	}
	chart, err := xuankong.ComputeChart(at, int(input.ZuoShan), int(input.XiangShan))
	if err != nil {
		return XuankongLiuNianSeries{}, fmt.Errorf("xuankong.liunian: %w", err)
	}
	items, err := xuankong.ComputeLiuNianSeries(at, loc, &chart, shared.SeriesCountValue(input.Count))
	if err != nil {
		return XuankongLiuNianSeries{}, fmt.Errorf("xuankong.liunian: %w", err)
	}
	return XuankongLiuNianSeries{LiuNian: items}, nil
}
