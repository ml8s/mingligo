package liuyao

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/ml8s/mingligo/pkg/liuyao"
)

// coinsCastingOutput is the wire face of a coins receipt.
type coinsCastingOutput struct {
	Mode           liuyao.CastMode       `json:"fang_shi" jsonschema:"实际使用的起卦模式。"`
	Order          liuyao.OrderName      `json:"yao_xu" jsonschema:"爻序；当前固定为初爻到上爻。"`
	CoinConvention liuyao.CoinConvention `json:"tong_qian_yue_ding" jsonschema:"coins 模式的铜钱记分约定。"`
	Rounds         []liuyao.CoinRound    `json:"tong_qian_ji_lu" jsonschema:"coins 模式的六组铜钱记录。"`
	Yaos           [6]int                `json:"yao_zhi" jsonschema:"六个爻值，初爻到上爻。"`
	DongYao        []int                 `json:"dong_yao" jsonschema:"动爻位置列表，1-6。"`
}

// yaosCastingOutput is the wire face of a user-supplied six-value receipt.
type yaosCastingOutput struct {
	Mode    liuyao.CastMode  `json:"fang_shi" jsonschema:"实际使用的起卦模式。"`
	Order   liuyao.OrderName `json:"yao_xu" jsonschema:"爻序；当前固定为初爻到上爻。"`
	Yaos    [6]int           `json:"yao_zhi" jsonschema:"六个爻值，初爻到上爻。"`
	DongYao []int            `json:"dong_yao" jsonschema:"动爻位置列表，1-6。"`
}

type matterFocusView struct {
	Kind        string `json:"kind"`
	Matter      string `json:"matter"`
	Perspective string `json:"perspective"`
}

type yongShenFocusView struct {
	Kind   string `json:"kind"`
	QuYong string `json:"qu_yong"`
}

type autoCastingView struct {
	Mode QiguaMode `json:"fang_shi"`
}

type coinsCastingView struct {
	Mode   QiguaMode  `json:"fang_shi"`
	Rounds CoinRounds `json:"tong_qian_ji_lu"`
}

type yaosCastingView struct {
	Mode QiguaMode `json:"fang_shi"`
	Yaos YaoValues `json:"yao_zhi"`
}

// QiguaInputSchema returns the closed request contract for the MingliGo HTTP API.
func QiguaInputSchema() (json.RawMessage, error) {
	focus, err := focusSchema()
	if err != nil {
		return nil, err
	}
	autoOrigin, err := jsonschema.For[autoCastingView](requestSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("auto origin schema: %w", err)
	}
	auto, err := requestBranchSchema(
		autoOrigin,
		"fang_shi", string(QiguaModeAuto), focus,
	)
	if err != nil {
		return nil, fmt.Errorf("auto qigua request schema: %w", err)
	}
	coinsOrigin, err := jsonschema.For[coinsCastingView](requestSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("coins origin schema: %w", err)
	}
	coins, err := requestBranchSchema(
		coinsOrigin,
		"fang_shi", string(QiguaModeCoins), focus,
	)
	if err != nil {
		return nil, fmt.Errorf("coins qigua request schema: %w", err)
	}
	yaosOrigin, err := jsonschema.For[yaosCastingView](requestSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("yaos origin schema: %w", err)
	}
	yaos, err := requestBranchSchema(
		yaosOrigin,
		"fang_shi", string(QiguaModeYaos), focus,
	)
	if err != nil {
		return nil, fmt.Errorf("yaos qigua request schema: %w", err)
	}
	return marshalSchema(map[string]any{
		"type":  "object",
		"oneOf": []json.RawMessage{auto, coins, yaos},
	})
}

// ChartInputSchema returns the immutable event input shared.
func ChartInputSchema() (json.RawMessage, error) {
	raw, err := marshalSchemaFor[ChartInput]()
	if err != nil {
		return nil, err
	}
	return WitheventSchema(raw)
}

// castingSchema returns the canonical coins/yaos output one-of shared.
func castingSchema() (json.RawMessage, error) {
	options := outputSchemaOptions()
	coins, err := jsonschema.For[coinsCastingOutput](options)
	if err != nil {
		return nil, fmt.Errorf("coins casting schema: %w", err)
	}
	yaos, err := jsonschema.For[yaosCastingOutput](options)
	if err != nil {
		return nil, fmt.Errorf("yaos casting schema: %w", err)
	}
	constSchema(coins.Properties["fang_shi"], string(liuyao.CastModeCoins))
	constSchema(coins.Properties["yao_xu"], string(liuyao.OrderBottomUp))
	constSchema(yaos.Properties["fang_shi"], string(liuyao.CastModeYaos))
	constSchema(yaos.Properties["yao_xu"], string(liuyao.OrderBottomUp))

	rounds := coins.Properties["tong_qian_ji_lu"]
	rounds.MinItems = intPtr(6)
	rounds.MaxItems = intPtr(6)
	roundItems := rounds.Items
	roundItems.MinItems = intPtr(3)
	roundItems.MaxItems = intPtr(3)
	roundItems.Properties["position"].Minimum = floatPtr(1)
	roundItems.Properties["position"].Maximum = floatPtr(6)
	roundItems.Properties["yao_value"].Minimum = floatPtr(6)
	roundItems.Properties["yao_value"].Maximum = floatPtr(9)

	convention := coins.Properties["tong_qian_yue_ding"]
	constAny(convention.Properties["正"], float64(liuyao.CoinHeadsScore))
	constAny(convention.Properties["反"], float64(liuyao.CoinTailsScore))

	setSixInts(coins.Properties["yao_zhi"])
	setMovingLines(coins.Properties["dong_yao"])
	setSixInts(yaos.Properties["yao_zhi"])
	setMovingLines(yaos.Properties["dong_yao"])

	return marshalSchema(map[string]any{
		"oneOf": []*jsonschema.Schema{coins, yaos},
	})
}

// eventSchema returns the immutable casting-event output shared.
func eventSchema() (json.RawMessage, error) {
	castingRaw, err := castingSchema()
	if err != nil {
		return nil, err
	}
	casting, err := rawToSchema(castingRaw)
	if err != nil {
		return nil, err
	}
	context, err := jsonschema.For[liuyao.QiguaCastingContextView](outputSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("casting context schema: %w", err)
	}
	event, err := jsonschema.For[liuyao.QiguaEventView](outputSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("casting event schema: %w", err)
	}
	event.Properties["qi_gua_ji_lu"] = casting
	event.Properties["qi_gua_qing_jing"] = context
	return marshalSchema(event)
}

// QiguaOutputSchema returns the complete qigua output shared.
func QiguaOutputSchema() (json.RawMessage, error) {
	eventRaw, err := eventSchema()
	if err != nil {
		return nil, err
	}
	event, err := rawToSchema(eventRaw)
	if err != nil {
		return nil, err
	}
	view, err := jsonschema.For[liuyao.QiguaView](outputSchemaOptions())
	if err != nil {
		return nil, fmt.Errorf("qigua view schema: %w", err)
	}
	view.Properties["qi_gua"] = event
	return marshalSchema(view)
}

// WitheventSchema replaces the casting face in a schema that embeds the event.
func WitheventSchema(document json.RawMessage) (json.RawMessage, error) {
	castingRaw, err := castingSchema()
	if err != nil {
		return nil, err
	}
	casting, err := rawToSchema(castingRaw)
	if err != nil {
		return nil, err
	}
	var parsed map[string]any
	if err := json.Unmarshal(document, &parsed); err != nil {
		return nil, fmt.Errorf("qigua event host schema: %w", err)
	}
	properties, ok := parsed["properties"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("qigua event host schema has no properties")
	}
	event, ok := properties["qi_gua"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("qigua event host schema has no qi_gua property")
	}
	eventProperties, ok := event["properties"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("qigua event host schema has no event properties")
	}
	eventProperties["qi_gua_ji_lu"] = casting
	return json.Marshal(parsed)
}
