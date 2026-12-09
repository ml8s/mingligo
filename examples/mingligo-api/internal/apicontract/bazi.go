package apicontract

import (
	"context"
	"fmt"
	"time"

	bazicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazi"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/bazi"
	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// BaziChart returns the canonical, domain-aggregated natal chart view.
// year/month from solar-term events and day/hour from LAST + 子时.
// BaziChartCompute returns the canonical, domain-aggregated natal chart view.
func BaziChart(_ context.Context, input bazicontract.ChartInput) (bazi.ChartView, error) {
	chart, err := baziChart(input.Subject)
	if err != nil {
		return bazi.ChartView{}, fmt.Errorf("bazi.chart: %w", err)
	}
	return chart.View(), nil
}

func baziChart(subject shared.NatalSubject) (bazi.Chart, error) {
	at, _, err := shared.ParseStandardTime(subject.StandardTime)
	if err != nil {
		return bazi.Chart{}, fmt.Errorf("subject.standard_time: %w", err)
	}
	gender, err := ganzhi.EncodeGender(string(subject.Gender))
	if err != nil {
		return bazi.Chart{}, fmt.Errorf("subject.gender: %w", err)
	}
	chart, err := bazi.ComputeChart(at, float64(subject.Longitude), gender)
	if err != nil {
		return bazi.Chart{}, fmt.Errorf("bazi.chart: %w", err)
	}
	return chart, nil
}

func baziCore(subject shared.NatalSubject) (bazi.Core, error) {
	at, _, err := shared.ParseStandardTime(subject.StandardTime)
	if err != nil {
		return bazi.Core{}, fmt.Errorf("subject.standard_time: %w", err)
	}
	gender, err := ganzhi.EncodeGender(string(subject.Gender))
	if err != nil {
		return bazi.Core{}, fmt.Errorf("subject.gender: %w", err)
	}
	core, err := bazi.ComputeCore(at, float64(subject.Longitude), gender)
	if err != nil {
		return bazi.Core{}, fmt.Errorf("bazi.core: %w", err)
	}
	return core, nil
}

// ── typed handlers for the remaining bazi tools ──

// BaziBond returns cross-chart facts for two bazi charts.
func BaziBond(_ context.Context, input BaziBondInput) (bazi.BondView, error) {
	coreA, err := baziCore(input.A.Subject)
	if err != nil {
		return bazi.BondView{}, fmt.Errorf("bazi.bond: chart a: %w", err)
	}
	coreB, err := baziCore(input.B.Subject)
	if err != nil {
		return bazi.BondView{}, fmt.Errorf("bazi.bond: chart b: %w", err)
	}
	bond, err := bazi.ComputeBond(coreA, coreB)
	if err != nil {
		return bazi.BondView{}, fmt.Errorf("bazi.bond: %w", err)
	}
	return bond.View(), nil
}

// BaziLiunian is the atomic liu-nian domain capability.
func BaziLiunian(_ context.Context, input bazicontract.LiunianInput) (bazicontract.LiunianOutput, error) {
	core, at, loc, count, err := baziSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return bazicontract.LiunianOutput{}, fmt.Errorf("bazi.liunian: %w", err)
	}
	items, err := bazi.ComputeLiuNianSeries(core, at, loc, count)
	if err != nil {
		return bazicontract.LiunianOutput{}, fmt.Errorf("bazi.liunian: %w", err)
	}
	out := bazicontract.LiunianOutput{LiuNian: make([]bazi.LiuNianOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuNian = append(out.LiuNian, item.View())
	}
	return out, nil
}

// BaziLiuyue is the atomic liu-yue domain capability.
func BaziLiuyue(_ context.Context, input bazicontract.LiuyueInput) (bazicontract.LiuyueOutput, error) {
	core, at, loc, count, err := baziSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return bazicontract.LiuyueOutput{}, fmt.Errorf("bazi.liuyue: %w", err)
	}
	items, err := bazi.ComputeLiuYueSeries(core, at, loc, count)
	if err != nil {
		return bazicontract.LiuyueOutput{}, fmt.Errorf("bazi.liuyue: %w", err)
	}
	out := bazicontract.LiuyueOutput{LiuYue: make([]bazi.LiuYueOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuYue = append(out.LiuYue, item.View())
	}
	return out, nil
}

// BaziLiuri is the atomic liu-ri domain capability.
func BaziLiuri(_ context.Context, input bazicontract.LiuriInput) (bazicontract.LiuriOutput, error) {
	core, at, loc, count, err := baziSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return bazicontract.LiuriOutput{}, fmt.Errorf("bazi.liuri: %w", err)
	}
	items, err := bazi.ComputeLiuRiSeries(core, at, loc, float64(input.Longitude), count)
	if err != nil {
		return bazicontract.LiuriOutput{}, fmt.Errorf("bazi.liuri: %w", err)
	}
	out := bazicontract.LiuriOutput{LiuRi: make([]bazi.LiuRiOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuRi = append(out.LiuRi, item.View())
	}
	return out, nil
}

// BaziLiushi is the atomic liu-shi domain capability.
func BaziLiushi(_ context.Context, input bazicontract.LiushiInput) (bazicontract.LiushiOutput, error) {
	core, at, loc, count, err := baziSeriesInput(input.Subject, input.StandardTime, input.Count)
	if err != nil {
		return bazicontract.LiushiOutput{}, fmt.Errorf("bazi.liushi: %w", err)
	}
	items, err := bazi.ComputeLiuShiSeries(core, at, loc, float64(input.Longitude), count)
	if err != nil {
		return bazicontract.LiushiOutput{}, fmt.Errorf("bazi.liushi: %w", err)
	}
	out := bazicontract.LiushiOutput{LiuShi: make([]bazi.LiuShiOutputView, 0, len(items))}
	for _, item := range items {
		out.LiuShi = append(out.LiuShi, item.View())
	}
	return out, nil
}

// BaziXiaoyun is the atomic xiao-yun domain capability.
func BaziXiaoyun(_ context.Context, input bazicontract.XiaoyunInput) (bazicontract.XiaoyunOutput, error) {
	core, err := baziCore(input.Subject)
	if err != nil {
		return bazicontract.XiaoyunOutput{}, fmt.Errorf("bazi.xiaoyun: %w", err)
	}
	items, err := bazi.ComputeXiaoYunSeries(core, shared.SeriesCountValue(input.Count))
	if err != nil {
		return bazicontract.XiaoyunOutput{}, fmt.Errorf("bazi.xiaoyun: %w", err)
	}
	out := bazicontract.XiaoyunOutput{XiaoYun: make([]bazi.XiaoYunItemView, 0, len(items))}
	for _, item := range items {
		out.XiaoYun = append(out.XiaoYun, item.View())
	}
	return out, nil
}

func baziSeriesInput(
	subject shared.NatalSubject,
	standardTime shared.StandardTime,
	count *shared.SeriesCount,
) (bazi.Core, time.Time, *time.Location, int, error) {
	core, err := baziCore(subject)
	if err != nil {
		return bazi.Core{}, time.Time{}, nil, 0, err
	}
	at, loc, err := shared.ParseStandardTime(standardTime)
	if err != nil {
		return bazi.Core{}, time.Time{}, nil, 0, err
	}
	return core, at, loc, shared.SeriesCountValue(count), nil
}
