package apicontract

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	liuyaocontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/liuyao"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/liuyao"
)

// Shared Liuyao request contracts are defined by internal/apicontract/liuyao.
type (
	// LiuyaoCoinRoundsInput is the request input of liuyao coin casting.
	LiuyaoCoinRoundsInput = liuyaocontract.CoinRounds
	// LiuyaoYaoValuesInput is the request input of liuyao value casting.
	LiuyaoYaoValuesInput = liuyaocontract.YaoValues
	// LiuyaoQiguaOriginInput selects the 起卦 origin mode.
	LiuyaoQiguaOriginInput = liuyaocontract.QiguaOrigin
	// LiuyaoFocus is the 用神 focus of a liuyao request.
	LiuyaoFocus = liuyaocontract.Focus
	// LiuyaoQiguaContext records where/how a casting happened.
	LiuyaoQiguaContext = liuyaocontract.QiguaContext
	// LiuyaoQiguaInput is the request input of the liuyao_qigua capability.
	LiuyaoQiguaInput = liuyaocontract.QiguaInput
	// LiuyaoChartInput is the request input of the liuyao_chart capability.
	LiuyaoChartInput = liuyaocontract.ChartInput
)

// ChartResult is the wire output of one liuyao chart capability.
type ChartResult = liuyaocontract.ChartResult

// liuyaoResolveFocus only validates the wire shape and delegates the命理
// matter→用神 rule to the domain. The adapter owns no命理判断.
func liuyaoResolveFocus(focus LiuyaoFocus) (string, error) {
	switch focus.Kind {
	case "matter":
		if focus.QuYong != "" {
			return "", fmt.Errorf("matter focus does not accept qu_yong")
		}
		yongShen, err := liuyao.YongShenFromMatter(focus.Matter, focus.Perspective)
		if err != nil {
			return "", fmt.Errorf("matter focus: %w", err)
		}
		return liuyao.DecodeYongShen(yongShen), nil
	case "qu_yong":
		if focus.Matter != "" || focus.Perspective != "" {
			return "", fmt.Errorf("qu_yong focus does not accept matter or perspective")
		}
		if focus.QuYong == "" {
			return "", fmt.Errorf("qu_yong focus requires qu_yong")
		}
		if _, err := liuyao.EncodeYongShen(focus.QuYong); err != nil {
			return "", fmt.Errorf("invalid qu_yong focus: %w", err)
		}
		return focus.QuYong, nil
	default:
		return "", fmt.Errorf("focus.kind must be matter/qu_yong")
	}
}

// LiuyaoQigua creates one immutable casting event from the shared shared.
func LiuyaoQigua(_ context.Context, input LiuyaoQiguaInput) (liuyao.QiguaView, error) {
	yongShen, err := liuyaoResolveFocus(input.CastingContext.Focus)
	if err != nil {
		return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: invalid focus: %w", err)
	}
	if _, _, err := shared.ParseStandardTime(StandardTime(input.CastingContext.StandardTime)); err != nil {
		return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: %w", err)
	}
	if input.CastingContext.Longitude < -180 || input.CastingContext.Longitude > 180 {
		return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: longitude must be within [-180,180], got %v", input.CastingContext.Longitude)
	}

	var casting liuyao.Casting
	request := input.Origin
	switch request.Mode {
	case liuyaocontract.QiguaModeAuto:
		if request.Rounds != nil || request.Yaos != nil {
			return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: auto mode does not accept rounds or yaos")
		}
		casting, err = liuyao.SecureQigua()
	case liuyaocontract.QiguaModeCoins:
		if request.Yaos != nil {
			return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: coins mode accepts rounds only")
		}
		if len(request.Rounds) != 6 {
			return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: casting.coins requires exactly 6 rounds, got %d", len(request.Rounds))
		}
		rounds := make([][]liuyao.CoinFace, 0, 6)
		for _, round := range request.Rounds {
			coins := make([]liuyao.CoinFace, 0, 3)
			for _, coin := range round {
				coins = append(coins, coin)
			}
			rounds = append(rounds, coins)
		}
		casting, err = liuyao.NewCoinsCasting(rounds)
	case liuyaocontract.QiguaModeYaos:
		if request.Rounds != nil {
			return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: yaos mode accepts yaos only")
		}
		if len(request.Yaos) != 6 {
			return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: casting.yaos requires exactly 6 values, got %d", len(request.Yaos))
		}
		var values [6]int
		copy(values[:], request.Yaos)
		casting, err = liuyao.NewValuesCasting(values)
	default:
		return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: casting.mode unsupported %q", string(request.Mode))
	}
	if err != nil {
		return liuyao.QiguaView{}, fmt.Errorf("liuyao_qigua: %w", err)
	}

	var result liuyao.QiguaView
	result.Event.Casting = casting.QiguaCastingView()
	result.Event.CastingContext = liuyao.QiguaCastingContextView{
		StandardTime: input.CastingContext.StandardTime,
		Longitude:    input.CastingContext.Longitude,
		QuYong:       string(yongShen),
	}
	return result, nil
}

// qiguaInputSchema publishes the domain-owned closed request shared.
func qiguaInputSchema(_ *jsonschema.ForOptions) (json.RawMessage, error) {
	return liuyaocontract.QiguaInputSchema()
}

// liuyaoChartInputSchema embeds the same domain-owned event shared.
func liuyaoChartInputSchema(_ *jsonschema.ForOptions) (json.RawMessage, error) {
	return liuyaocontract.ChartInputSchema()
}

// qiguaOutputSchema publishes the domain-owned closed casting shared.
func qiguaOutputSchema(_ *jsonschema.ForOptions) (json.RawMessage, error) {
	return liuyaocontract.QiguaOutputSchema()
}

// liuyaoChartOutputSchema embeds the same domain-owned event shared.
func liuyaoChartOutputSchema(options *jsonschema.ForOptions) (json.RawMessage, error) {
	raw, err := outputSchemaFor[ChartResult](options)
	if err != nil {
		return nil, err
	}
	return liuyaocontract.WitheventSchema(raw)
}

// LiuyaoChart derives the chart from the shared immutable event shared.
func LiuyaoChart(_ context.Context, input LiuyaoChartInput) (ChartResult, error) {
	if input.Event == nil {
		return ChartResult{}, fmt.Errorf("liuyao.chart: event is required")
	}
	casting, err := liuyao.CastingFromView(input.Event.Casting)
	if err != nil {
		return ChartResult{}, fmt.Errorf("liuyao.chart: invalid casting: %w", err)
	}
	standard, _, err := shared.ParseStandardTime(StandardTime(input.Event.CastingContext.StandardTime))
	if err != nil {
		return ChartResult{}, fmt.Errorf("liuyao.chart: %w", err)
	}
	ys, err := liuyao.EncodeYongShen(input.Event.CastingContext.QuYong)
	if err != nil {
		return ChartResult{}, fmt.Errorf("liuyao.chart: %w", err)
	}
	chart, err := liuyao.ComputeChart(standard, input.Event.CastingContext.Longitude, ys, casting.Yaos)
	if err != nil {
		return ChartResult{}, fmt.Errorf("liuyao.chart: %w", err)
	}
	return ChartResult{
		Event: *input.Event,
		Chart: chart.View(),
	}, nil
}
