package apicontract

import (
	"context"
	"fmt"

	qimencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/qimen"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/qimen"
)

// QimenChartInput is the request input of the qimen_chart capability.
type (
	// QimenChartInput is the request input of the qimen_chart capability.
	QimenChartInput = qimencontract.ChartInput
	// QimenChartOutput is the wire output of the qimen_chart capability.
	QimenChartOutput = qimencontract.ChartOutput
)

// QimenChart computes a qimen chart for an explicitly selected method.
// QimenChartInput is the request input of the qimenchart capability.
func QimenChart(_ context.Context, input QimenChartInput) (QimenChartOutput, error) {
	at, _, err := shared.ParseStandardTime(input.StandardTime)
	if err != nil {
		return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
	}
	method, err := qimen.ResolveMethodWithOptions(
		string(input.Method.Scope), string(input.Method.School), string(input.Method.DingjuMethod),
		string(input.Method.QuarterRule), string(input.Method.BaseDingjuMethod),
		string(input.Method.DunSource), string(input.Method.HourBoundary),
	)
	if err != nil {
		return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
	}
	if method.School == qimen.SchoolJinhanYuJing {
		if len(input.YongShen) > 0 || input.Subject != nil {
			return QimenChartOutput{}, fmt.Errorf("qimen.chart: jinhan_yujing does not support yong_shen or subject")
		}
		jinhan, err := qimen.ComputeJinhanChart(at, float64(input.Longitude))
		if err != nil {
			return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
		}
		view := jinhan.View()
		return QimenChartOutput{Jinhan: &view}, nil
	}
	var birthDate qimen.BirthDate
	if input.Subject != nil {
		birthAt, _, err := shared.ParseStandardTime(input.Subject.StandardTime)
		if err != nil {
			return QimenChartOutput{}, fmt.Errorf("qimen.chart: subject.standard_time: %w", err)
		}
		birthDate = qimen.BirthDate{
			Time:      birthAt,
			Precision: qimen.BirthDateMoment,
			Has:       true,
		}
	}
	if len(input.YongShen) > 0 || birthDate.Has {
		symbols := make([]qimen.YongShenSymbol, 0, len(input.YongShen))
		for _, name := range input.YongShen {
			symbol, err := qimen.EncodeYongShen(name)
			if err != nil {
				return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
			}
			symbols = append(symbols, symbol)
		}
		result, err := qimen.ComputeChartWithYongShenAndMethod(at, float64(input.Longitude), symbols, birthDate, method)
		if err != nil {
			return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
		}
		view, err := result.View()
		if err != nil {
			return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
		}
		return QimenChartOutput{Standard: &view}, nil
	}
	result, err := qimen.ComputeChartWithMethod(at, float64(input.Longitude), method)
	if err != nil {
		return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
	}
	view, err := result.View()
	if err != nil {
		return QimenChartOutput{}, fmt.Errorf("qimen.chart: %w", err)
	}
	return QimenChartOutput{Standard: &view}, nil
}
