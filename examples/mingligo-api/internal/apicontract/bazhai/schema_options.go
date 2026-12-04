package bazhai

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// Add registers bazhai trigram constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[EightGuaName](options, schema.Enum(
		"坎", "坤", "震", "巽", "乾", "兑", "艮", "离",
	))
}
