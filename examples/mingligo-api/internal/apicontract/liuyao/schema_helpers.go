package liuyao

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/ml8s/mingligo/pkg/liuyao"
)

func requestSchemaOptions() *jsonschema.ForOptions {
	return &jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[liuyao.CoinFace](): {
			Type: "string", Enum: []any{liuyao.CoinFaceHeads, liuyao.CoinFaceTails},
		},
		reflect.TypeFor[liuyao.YaoLabel](): {
			Type: "string",
			Enum: []any{liuyao.YaoLabelLaoYin, liuyao.YaoLabelShaoYang, liuyao.YaoLabelShaoYin, liuyao.YaoLabelLaoYang},
		},
		reflect.TypeFor[liuyao.YaoType](): {
			Type: "integer", Minimum: floatPtr(6), Maximum: floatPtr(9),
		},
	}}
}

func outputSchemaOptions() *jsonschema.ForOptions {
	return &jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[liuyao.CoinFace](): {
			Type: "string", Enum: []any{liuyao.CoinFaceHeads, liuyao.CoinFaceTails},
		},
		reflect.TypeFor[liuyao.YaoLabel](): {
			Type: "string",
			Enum: []any{liuyao.YaoLabelLaoYin, liuyao.YaoLabelShaoYang, liuyao.YaoLabelShaoYin, liuyao.YaoLabelLaoYang},
		},
	}}
}

func marshalSchema(value any) (json.RawMessage, error) {
	switch schema := value.(type) {
	case json.RawMessage:
		return schema, nil
	case *jsonschema.Schema:
		raw, err := schema.MarshalJSON()
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	default:
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	}
}

func marshalSchemaFor[T any]() (json.RawMessage, error) {
	schema, err := jsonschema.For[T](&jsonschema.ForOptions{})
	if err != nil {
		return nil, err
	}
	raw, err := schema.MarshalJSON()
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

func rawToSchema(raw json.RawMessage) (*jsonschema.Schema, error) {
	var schema jsonschema.Schema
	if err := schema.UnmarshalJSON(raw); err != nil {
		return nil, fmt.Errorf("decode json schema: %w", err)
	}
	return &schema, nil
}

func constSchema(schema *jsonschema.Schema, value string) {
	if schema == nil {
		return
	}
	constAny(schema, value)
}

func constAny(schema *jsonschema.Schema, value any) {
	if schema == nil {
		return
	}
	schema.Const = &value
	schema.Enum = nil
}

func intPtr(value int) *int { return &value }

func floatPtr(value float64) *float64 { return &value }

func setSixInts(schema *jsonschema.Schema) {
	if schema == nil {
		return
	}
	schema.MinItems = intPtr(6)
	schema.MaxItems = intPtr(6)
	if schema.Items != nil {
		schema.Items.Minimum = floatPtr(6)
		schema.Items.Maximum = floatPtr(9)
	}
}

func setMovingLines(schema *jsonschema.Schema) {
	if schema == nil || schema.Items == nil {
		return
	}
	schema.Items.Minimum = floatPtr(1)
	schema.Items.Maximum = floatPtr(6)
}
