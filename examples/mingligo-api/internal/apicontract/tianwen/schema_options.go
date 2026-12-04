package tianwen

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// Add registers tianwen calendar-kind constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[CalendarKind](options, schema.Enum("solar", "lunar"))
}
