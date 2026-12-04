package xuankong

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// Add registers twenty-four mountain constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[MountainIndex](options, &jsonschema.Schema{
		Type: "integer", Minimum: jsonschema.Ptr(float64(0)), Maximum: jsonschema.Ptr(float64(23)),
	})
}
