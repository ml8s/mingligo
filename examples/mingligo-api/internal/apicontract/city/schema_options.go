package city

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// Add registers city input constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[CityName](options, &jsonschema.Schema{
		Type: "string", MinLength: jsonschema.Ptr(1), MaxLength: jsonschema.Ptr(128),
	})
	schema.Add[LevelName](options, schema.Enum("city", "county", "world"))
}
