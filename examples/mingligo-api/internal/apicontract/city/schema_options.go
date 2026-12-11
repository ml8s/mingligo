package city

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// Add registers city input constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[Name](options, &jsonschema.Schema{
		Type: "string", MinLength: jsonschema.Ptr(1), MaxLength: jsonschema.Ptr(128),
	})
	schema.Add[LevelName](options, schema.Enum("city", "county", "world"))
}

// OutputSchema returns the closed city output contract. Resolution is a
// transaction, so a successful response always carries a candidate.
func OutputSchema() (json.RawMessage, error) {
	options := schema.NewOptions()
	Add(options)
	root, err := schema.SchemaFor[Output](options)
	if err != nil {
		return nil, fmt.Errorf("city_info output schema: %w", err)
	}
	candidates, ok := root.Properties["candidates"]
	if !ok {
		return nil, fmt.Errorf("city_info output schema has no Candidates property")
	}
	candidates.Type = "array"
	candidates.Types = nil
	candidates.MinItems = schema.IntPtr(1)
	root.Properties["candidates"] = candidates
	raw, err := root.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal city_info output schema: %w", err)
	}
	return raw, nil
}
