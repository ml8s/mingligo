package liuyao

import (
	"encoding/json"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

func resolve(t *testing.T, raw json.RawMessage) *jsonschema.Resolved {
	t.Helper()
	var schema jsonschema.Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatalf("resolve schema: %v", err)
	}
	return resolved
}

func requireValid(t *testing.T, input map[string]any) {
	t.Helper()
	raw, err := QiguaInputSchema()
	if err != nil {
		t.Fatalf("QiguaInputSchema() error = %v", err)
	}
	if err := resolve(t, raw).Validate(input); err != nil {
		t.Fatalf("input should validate: %v", err)
	}
}

func requireInvalid(t *testing.T, input map[string]any, want string) {
	t.Helper()
	raw, err := QiguaInputSchema()
	if err != nil {
		t.Fatalf("QiguaInputSchema() error = %v", err)
	}
	err = resolve(t, raw).Validate(input)
	if err == nil {
		t.Fatalf("input should be invalid; want %s", want)
	}
}

func baseContext() map[string]any {
	return map[string]any{
		"shi_jian": "2026-06-06T12:00:00+08:00",
		"jing_du":  116.4,
		"focus":    map[string]any{"kind": "matter", "matter": "career"},
	}
}

func TestQiguaInputSchemaAcceptsAllModes(t *testing.T) {
	requireValid(t, map[string]any{"origin": map[string]any{"fang_shi": "auto"}, "qi_gua_qing_jing": baseContext()})
	requireValid(t, map[string]any{"origin": map[string]any{
		"fang_shi": "coins",
		"tong_qian_ji_lu": []any{
			[]any{"正", "正", "反"}, []any{"正", "反", "反"}, []any{"反", "反", "反"},
			[]any{"正", "反", "反"}, []any{"正", "正", "反"}, []any{"正", "反", "反"},
		},
	}, "qi_gua_qing_jing": baseContext()})
	requireValid(t, map[string]any{"origin": map[string]any{
		"fang_shi": "yaos", "yao_zhi": []any{7, 8, 7, 8, 7, 8},
	}, "qi_gua_qing_jing": baseContext()})
}

func TestQiguaInputSchemaRejectsCrossModeFields(t *testing.T) {
	requireInvalid(t, map[string]any{"origin": map[string]any{
		"fang_shi": "auto", "yao_zhi": []any{7, 8, 7, 8, 7, 8},
	}, "qi_gua_qing_jing": baseContext()}, "additionalProperties")
	requireInvalid(t, map[string]any{"origin": map[string]any{
		"fang_shi": "yaos", "tong_qian_ji_lu": []any{},
	}, "qi_gua_qing_jing": baseContext()}, "additionalProperties")
}

func TestQiguaInputSchemaRejectsBadCoins(t *testing.T) {
	tests := []struct {
		name string
		rows []any
		want string
	}{
		{"count", []any{[]any{"正", "正", "反"}}, "minItems"},
		{"coin count", []any{[]any{"正", "正"}}, "minItems"},
		{"coin face", []any{[]any{"阴", "阳", "阳"}}, "enum"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireInvalid(t, map[string]any{"origin": map[string]any{
				"fang_shi": "coins", "tong_qian_ji_lu": tt.rows,
			}, "qi_gua_qing_jing": baseContext()}, tt.want)
		})
	}
}

func TestQiguaInputSchemaRejectsBadYaos(t *testing.T) {
	tests := []struct {
		name   string
		values []any
		want   string
	}{
		{"count", []any{7, 8, 7}, "minItems"},
		{"range", []any{5, 8, 7, 8, 7, 8}, "maximum"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireInvalid(t, map[string]any{"origin": map[string]any{
				"fang_shi": "yaos", "yao_zhi": tt.values,
			}, "qi_gua_qing_jing": baseContext()}, tt.want)
		})
	}
}

func TestQiguaInputSchemaRejectsBadContext(t *testing.T) {
	tests := []struct {
		name    string
		context map[string]any
		want    string
	}{
		{"time", func() map[string]any {
			c := baseContext()
			c["shi_jian"] = "not-rfc3339"
			return c
		}(), "date-time"},
		{"longitude low", func() map[string]any {
			c := baseContext()
			c["jing_du"] = -181.0
			return c
		}(), "minimum"},
		{"longitude high", func() map[string]any {
			c := baseContext()
			c["jing_du"] = 181.0
			return c
		}(), "maximum"},
		{"generic matter perspective", func() map[string]any {
			c := baseContext()
			c["focus"] = map[string]any{
				"kind": "matter", "matter": "career", "perspective": "male",
			}
			return c
		}(), "additionalProperties"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireInvalid(t, map[string]any{"origin": map[string]any{
				"fang_shi": "auto",
			}, "qi_gua_qing_jing": tt.context}, tt.want)
		})
	}
}

func TestChartInputSchemaEmbedsClosedCasting(t *testing.T) {
	raw, err := ChartInputSchema()
	if err != nil {
		t.Fatalf("ChartInputSchema() error = %v", err)
	}
	var schema struct {
		Properties struct {
			Event struct {
				Properties struct {
					Casting struct {
						OneOf []map[string]any `json:"oneOf"`
					} `json:"qi_gua_ji_lu"`
				} `json:"properties"`
			} `json:"qi_gua"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	if len(schema.Properties.Event.Properties.Casting.OneOf) != 2 {
		t.Fatalf("casting branches = %d, want 2", len(schema.Properties.Event.Properties.Casting.OneOf))
	}
}
