package apicontract

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/ml8s/mingligo/pkg/evidence"
)

// constrainSubjectEvidence replaces every free-form subject string in an
// aggregate evidence array with the registry-owned enum for one output. A
// method that declares a subject output must expose at least one such array.
func constrainSubjectEvidence(
	raw json.RawMessage,
	output evidence.SubjectOutput,
) (json.RawMessage, error) {
	keys, err := evidence.SubjectKeysForOutput(output)
	if err != nil {
		return nil, err
	}
	var root jsonschema.Schema
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("decode output schema: %w", err)
	}
	constrained := 0
	walkOutputSchema(&root, func(schema *jsonschema.Schema) {
		items := schema.Items
		if items == nil {
			return
		}
		subject := items.Properties["subject"]
		if subject == nil {
			return
		}
		values := make([]any, len(keys))
		for index, key := range keys {
			values[index] = key
		}
		subject.Type = "string"
		subject.Types = nil
		subject.Enum = values
		constrained++
	})
	if constrained == 0 {
		return nil, fmt.Errorf(
			"output %q has no aggregate evidence subject schema", output,
		)
	}
	var constrainedRaw bytes.Buffer
	encoder := json.NewEncoder(&constrainedRaw)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(&root); err != nil {
		return nil, fmt.Errorf("encode constrained output schema: %w", err)
	}
	return constrainedRaw.Bytes(), nil
}

func walkOutputSchema(schema *jsonschema.Schema, visitSchema func(*jsonschema.Schema)) {
	if schema == nil {
		return
	}
	visitSchema(schema)
	for _, child := range schema.Properties {
		walkOutputSchema(child, visitSchema)
	}
	for _, child := range schema.PatternProperties {
		walkOutputSchema(child, visitSchema)
	}
	walkOutputSchema(schema.AdditionalProperties, visitSchema)
	walkOutputSchema(schema.Items, visitSchema)
	for _, child := range schema.ItemsArray {
		walkOutputSchema(child, visitSchema)
	}
	for _, child := range schema.PrefixItems {
		walkOutputSchema(child, visitSchema)
	}
	for _, child := range schema.AllOf {
		walkOutputSchema(child, visitSchema)
	}
	for _, child := range schema.AnyOf {
		walkOutputSchema(child, visitSchema)
	}
	for _, child := range schema.OneOf {
		walkOutputSchema(child, visitSchema)
	}
	walkOutputSchema(schema.Not, visitSchema)
	walkOutputSchema(schema.If, visitSchema)
	walkOutputSchema(schema.Then, visitSchema)
	walkOutputSchema(schema.Else, visitSchema)
}
