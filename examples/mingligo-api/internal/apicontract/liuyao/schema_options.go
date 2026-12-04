package liuyao

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/liuyao"
)

// Add registers liuyao casting wire constraints.
func Add(options *jsonschema.ForOptions) {
	schema.Add[liuyao.CastMode](options, schema.Enum("coins", "yaos"))
	schema.Add[liuyao.CoinFace](options, schema.Enum("正", "反"))
	schema.Add[liuyao.YaoLabel](options, schema.Enum("老阴", "少阳", "少阴", "老阳"))
	schema.Add[liuyao.OrderName](options, schema.Enum("bottom_up"))
}
