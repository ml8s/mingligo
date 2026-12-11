package huangli

import (
	"fmt"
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

// ConstrainDaysOutput enforces the day-series runtime invariant after the
// complete API schema vocabulary has derived the typed view.
func ConstrainDaysOutput(root *jsonschema.Schema) error {
	days, ok := root.Properties["days"]
	if !ok {
		return fmt.Errorf("huangli_days output schema has no Days property")
	}
	days.Type = "array"
	days.Types = nil
	days.MinItems = schema.IntPtr(1)
	root.Properties["days"] = days
	return nil
}
