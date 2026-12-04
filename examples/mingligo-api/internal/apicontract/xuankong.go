package apicontract

import (
	"context"
	"fmt"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	xuankongcontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/xuankong"
	"github.com/ml8s/mingligo/pkg/xuankong"
)

// Xuankong wire contracts are defined by internal/apicontract/xuankong.
type (
	XuankongChartInput    = xuankongcontract.ChartInput
	XuankongLiunianInput  = xuankongcontract.LiunianInput
	XuankongLiuNianSeries = xuankongcontract.LiunianSeries
	XuankongMountainIndex = xuankongcontract.MountainIndex
	MountainIndex         = xuankongcontract.MountainIndex
)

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
