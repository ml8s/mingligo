// Package shared owns HTTP wire primitives and JSON Schema derivation helpers
// for the MingliGo API contract layer.
package shared

import (
	"encoding/json"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
)

// NewOptions returns an empty schema derivation context.
func NewOptions() *jsonschema.ForOptions {
	return &jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{}}
}

// Add installs one type schema into the derivation context.
func Add[T any](options *jsonschema.ForOptions, value *jsonschema.Schema) {
	options.TypeSchemas[reflect.TypeFor[T]()] = value
}

// SchemaOptions returns constraints shared by API wire contracts.
func SchemaOptions() *jsonschema.ForOptions {
	options := NewOptions()
	Add[json.RawMessage](options, &jsonschema.Schema{})
	Add[StandardTime](options, StandardTimeSchema())
	Add[Longitude](options, &jsonschema.Schema{
		Type: "number", Minimum: Ptr(float64(-180)), Maximum: Ptr(float64(180)),
	})
	Add[GenderName](options, Enum("male", "female"))
	Add[SeriesCount](options, &jsonschema.Schema{
		Type: "integer", Minimum: Ptr(float64(1)), Maximum: Ptr(float64(MaxSeriesCount)),
	})
	return options
}

// Enum builds a closed string enum.
func Enum(values ...string) *jsonschema.Schema {
	items := make([]any, 0, len(values))
	for _, value := range values {
		items = append(items, value)
	}
	return &jsonschema.Schema{Type: "string", Enum: items}
}

// StandardTimeSchema describes an RFC3339 value with an explicit fixed offset.
// The adapter rejects the unknown-offset spelling `-00:00` at runtime.
func StandardTimeSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:   "string",
		Format: "date-time",
		Pattern: `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:[0-5]\d(\.\d+)?` +
			`(Z|\+00:00|[+-]0[1-9]:[0-5]\d|[+-]1\d:[0-5]\d|[+-]2[0-3]:[0-5]\d)$`,
	}
}

// SchemaFor derives a schema for an API wire type.
func SchemaFor[T any](options *jsonschema.ForOptions) (*jsonschema.Schema, error) {
	return jsonschema.For[T](options)
}

// Ptr is a concise helper for schema bounds.
func Ptr[T any](value T) *T { return &value }

// IntPtr is retained for readable integer bounds.
func IntPtr(value int) *int { return &value }
