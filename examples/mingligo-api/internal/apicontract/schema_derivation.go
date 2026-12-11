package apicontract

import (
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

func inputSchemaFor[T any](options *jsonschema.ForOptions) (json.RawMessage, error) {
	schema, err := shared.SchemaFor[T](options)
	if err != nil {
		return nil, err
	}
	return schema.MarshalJSON()
}

func outputSchemaFor[T any](options *jsonschema.ForOptions) (json.RawMessage, error) {
	return outputSchemaForWith[T](options, nil)
}

func outputSchemaForWith[T any](
	options *jsonschema.ForOptions,
	transform func(*jsonschema.Schema) error,
) (json.RawMessage, error) {
	schema, err := shared.SchemaFor[T](options)
	if err != nil {
		return nil, err
	}
	if transform != nil {
		if err := transform(schema); err != nil {
			return nil, err
		}
	}
	return schema.MarshalJSON()
}
