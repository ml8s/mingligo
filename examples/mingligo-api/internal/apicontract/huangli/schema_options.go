package huangli

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// Add registers huangli event and count constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[Event](options, schema.Enum(
		"wedding", "engage", "opening", "sign", "move", "travel", "build",
		"exam", "medical", "sacrifice", "cleaning", "renovation",
		"bed_install", "income", "funeral",
	))
	schema.Add[Count](options, &jsonschema.Schema{
		Type: "integer", Minimum: jsonschema.Ptr(float64(1)), Maximum: jsonschema.Ptr(float64(30)),
	})
}
