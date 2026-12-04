package liuyao

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/ml8s/mingligo/pkg/liuyao"
)

func focusSchema() (json.RawMessage, error) {
	matter, err := marshalSchemaFor[matterFocusView]()
	if err != nil {
		return nil, fmt.Errorf("matter focus schema: %w", err)
	}
	matter, err = withConst(matter, "kind", "matter")
	if err != nil {
		return nil, err
	}
	matter, err = withEnum(matter, "matter",
		"self", "other", "parents", "children", "siblings",
		"wealth", "career", "study", "health", "legal", "home", "travel",
		"lost_item", "general", "family", "competition",
	)
	if err != nil {
		return nil, err
	}
	matter = withoutRequired(matter, "perspective")
	matter = withoutProperty(matter, "perspective")
	matter = withoutProperty(matter, "qu_yong")

	relationship, err := marshalSchemaFor[matterFocusView]()
	if err != nil {
		return nil, fmt.Errorf("relationship focus schema: %w", err)
	}
	relationship, err = withConst(relationship, "kind", "matter")
	if err != nil {
		return nil, err
	}
	relationship, err = withConst(relationship, "matter", "relationship")
	if err != nil {
		return nil, err
	}
	relationship, err = withEnum(relationship, "perspective", "male", "female")
	if err != nil {
		return nil, err
	}
	relationship, err = withRequired(relationship, "kind", "matter", "perspective")
	if err != nil {
		return nil, err
	}
	relationship = withoutProperty(relationship, "qu_yong")

	yongShen, err := marshalSchemaFor[yongShenFocusView]()
	if err != nil {
		return nil, fmt.Errorf("yongshen focus schema: %w", err)
	}
	yongShen, err = withConst(yongShen, "kind", "qu_yong")
	if err != nil {
		return nil, err
	}
	yongShen = withoutProperty(yongShen, "matter")
	yongShen = withoutProperty(yongShen, "perspective")

	return marshalSchema(map[string]any{
		"type":  "object",
		"oneOf": []json.RawMessage{matter, relationship, yongShen},
	})
}

func requestBranchSchema(
	origin *jsonschema.Schema,
	constField string,
	constValue string,
	focus json.RawMessage,
) (json.RawMessage, error) {
	if err := constFieldConst(origin, constField, constValue); err != nil {
		return nil, err
	}
	if constValue == string(QiguaModeCoins) {
		rounds, err := requireProperty(origin, "tong_qian_ji_lu")
		if err != nil {
			return nil, err
		}
		rounds.Type = "array"
		rounds.Types = nil
		rounds.MinItems = intPtr(6)
		rounds.MaxItems = intPtr(6)
		if rounds.Items == nil {
			return nil, fmt.Errorf("coins origin schema has no round items")
		}
		rounds.Items.Type = "array"
		rounds.Items.MinItems = intPtr(3)
		rounds.Items.MaxItems = intPtr(3)
		if coin := rounds.Items.Properties["coins"]; coin != nil && coin.Items != nil {
			coin.Items.Type = "string"
			coin.Items.Enum = []any{liuyao.CoinFaceHeads, liuyao.CoinFaceTails}
		}
	}
	if constValue == string(QiguaModeYaos) {
		values, err := requireProperty(origin, "yao_zhi")
		if err != nil {
			return nil, err
		}
		values.Type = "array"
		values.Types = nil
		values.MinItems = intPtr(6)
		values.MaxItems = intPtr(6)
		if values.Items == nil {
			return nil, fmt.Errorf("yaos origin schema has no value items")
		}
		values.Items.Type = "integer"
		values.Items.Minimum = floatPtr(6)
		values.Items.Maximum = floatPtr(9)
	}
	contextRaw, err := marshalSchemaFor[QiguaContext]()
	if err != nil {
		return nil, err
	}
	context, err := rawToSchema(contextRaw)
	if err != nil {
		return nil, err
	}
	if context.Properties == nil {
		return nil, fmt.Errorf("casting context schema has no properties")
	}
	if standardTime := context.Properties["shi_jian"]; standardTime != nil {
		standardTime.Format = "date-time"
		standardTime.Pattern = `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$`
	}
	if longitude := context.Properties["jing_du"]; longitude != nil {
		longitude.Minimum = floatPtr(-180)
		longitude.Maximum = floatPtr(180)
	}
	contextRaw, err = marshalSchema(context)
	if err != nil {
		return nil, err
	}
	focusRaw, err := marshalSchema(focus)
	if err != nil {
		return nil, err
	}
	contextRaw, err = withProperty(contextRaw, "focus", focusRaw)
	if err != nil {
		return nil, fmt.Errorf("focus property: %w", err)
	}
	input, err := marshalSchemaFor[QiguaInput]()
	if err != nil {
		return nil, err
	}
	originRaw, err := marshalSchema(origin)
	if err != nil {
		return nil, err
	}
	input, err = withProperty(input, "origin", originRaw)
	if err != nil {
		return nil, fmt.Errorf("origin property: %w", err)
	}
	result, err := withProperty(input, "qi_gua_qing_jing", contextRaw)
	if err != nil {
		return nil, fmt.Errorf("context property: %w", err)
	}
	return result, nil
}

func constFieldConst(schema *jsonschema.Schema, field, value string) error {
	if schema == nil || schema.Properties == nil || schema.Properties[field] == nil {
		return fmt.Errorf("request schema has no %s property", field)
	}
	constAny(schema.Properties[field], value)
	return nil
}

func requireProperty(schema *jsonschema.Schema, field string) (*jsonschema.Schema, error) {
	if schema == nil || schema.Properties == nil || schema.Properties[field] == nil {
		return nil, fmt.Errorf("request schema has no %s property", field)
	}
	return schema.Properties[field], nil
}

func schemaMap(document json.RawMessage) (map[string]any, error) {
	var parsed map[string]any
	if err := json.Unmarshal(document, &parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func withConst(document json.RawMessage, field, value string) (json.RawMessage, error) {
	parsed, err := schemaMap(document)
	if err != nil {
		return nil, err
	}
	properties, ok := parsed["properties"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema has no properties")
	}
	property, ok := properties[field].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema has no %s property", field)
	}
	property["const"] = value
	delete(property, "enum")
	return marshalSchema(parsed)
}

func withEnum(document json.RawMessage, field string, values ...string) (json.RawMessage, error) {
	parsed, err := schemaMap(document)
	if err != nil {
		return nil, err
	}
	properties, ok := parsed["properties"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema has no properties")
	}
	property, ok := properties[field].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema has no %s property", field)
	}
	enum := make([]any, len(values))
	for index, value := range values {
		enum[index] = value
	}
	property["enum"] = enum
	delete(property, "const")
	return marshalSchema(parsed)
}

func withRequired(document json.RawMessage, fields ...string) (json.RawMessage, error) {
	parsed, err := schemaMap(document)
	if err != nil {
		return nil, err
	}
	required := make([]any, len(fields))
	for index, field := range fields {
		required[index] = field
	}
	parsed["required"] = required
	return marshalSchema(parsed)
}

func withoutRequired(document json.RawMessage, field string) json.RawMessage {
	parsed, err := schemaMap(document)
	if err != nil {
		return document
	}
	required, ok := parsed["required"].([]any)
	if !ok {
		return document
	}
	filtered := make([]any, 0, len(required))
	for _, item := range required {
		if item == field {
			continue
		}
		filtered = append(filtered, item)
	}
	parsed["required"] = filtered
	raw, err := marshalSchema(parsed)
	if err != nil {
		return document
	}
	return raw
}

func withoutProperty(document json.RawMessage, field string) json.RawMessage {
	parsed, err := schemaMap(document)
	if err != nil {
		return document
	}
	if properties, ok := parsed["properties"].(map[string]any); ok {
		delete(properties, field)
	}
	raw, err := marshalSchema(parsed)
	if err != nil {
		return document
	}
	return raw
}

func withProperty(document json.RawMessage, field string, replacement json.RawMessage) (json.RawMessage, error) {
	parsed, err := schemaMap(document)
	if err != nil {
		return nil, err
	}
	properties, ok := parsed["properties"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema has no properties")
	}
	var replacementValue any
	if err := json.Unmarshal(replacement, &replacementValue); err != nil {
		return nil, err
	}
	properties[field] = replacementValue
	return marshalSchema(parsed)
}
