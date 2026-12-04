package shared

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
)

// AtomicInputSchema derives a closed request schema and gives count a visible
// canonical default.
func AtomicInputSchema[T any](options *jsonschema.ForOptions) (json.RawMessage, error) {
	root, err := SchemaFor[T](options)
	if err != nil {
		return nil, fmt.Errorf("derive atomic input schema: %w", err)
	}
	if property, ok := root.Properties["count"]; ok {
		property.Default = json.RawMessage("1")
	}
	return CloseObjectSchema(root)
}

// SeriesOutputSchema publishes one view-array root for an atomic time series.
func SeriesOutputSchema[T any](options *jsonschema.ForOptions, rootName string, minItems, maxItems int) (json.RawMessage, error) {
	root, err := SchemaFor[T](options)
	if err != nil {
		return nil, fmt.Errorf("derive atomic output schema: %w", err)
	}
	property, ok := root.Properties[rootName]
	if !ok {
		return nil, fmt.Errorf("atomic output schema has no %q root", rootName)
	}
	property.Type = "array"
	property.Types = nil
	property.MinItems = IntPtr(minItems)
	property.MaxItems = IntPtr(maxItems)
	root.MinProperties = IntPtr(1)
	root.MaxProperties = IntPtr(1)
	return root.MarshalJSON()
}

// CloseObjectSchema rejects unknown wire fields.
func CloseObjectSchema(root *jsonschema.Schema) (json.RawMessage, error) {
	raw, err := root.MarshalJSON()
	if err != nil {
		return nil, err
	}
	document := map[string]any{}
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, err
	}
	document["additionalProperties"] = false
	return json.Marshal(document)
}
