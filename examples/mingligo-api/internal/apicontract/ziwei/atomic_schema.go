package ziwei

import (
	"encoding/json"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/ziwei"
)

func atomicInputSchema[T any]() (json.RawMessage, error) {
	return shared.AtomicInputSchema[T](SchemaOptions())
}

func atomicOutputSchema[T any](rootName string) (json.RawMessage, error) {
	return shared.SeriesOutputSchema[T](SchemaOptions(), rootName, 1, ziwei.MaxSeriesCount)
}

// LiunianInputSchema returns the canonical ziwei_liunian input contract.
func LiunianInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiunianInput]() }

// LiunianOutputSchema returns the canonical ziwei_liunian output contract.
func LiunianOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiunianOutput]("liu_nian")
}

// LiuyueInputSchema returns the canonical ziwei_liuyue input contract.
func LiuyueInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiuyueInput]() }

// LiuyueOutputSchema returns the canonical ziwei_liuyue output contract.
func LiuyueOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiuyueOutput]("liu_yue")
}

// LiuriInputSchema returns the canonical ziwei_liuri input contract.
func LiuriInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiuriInput]() }

// LiuriOutputSchema returns the canonical ziwei_liuri output contract.
func LiuriOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiuriOutput]("liu_ri")
}

// LiushiInputSchema returns the canonical ziwei_liushi input contract.
func LiushiInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiushiInput]() }

// LiushiOutputSchema returns the canonical ziwei_liushi output contract.
func LiushiOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiushiOutput]("liu_shi")
}

// XiaoxianInputSchema returns the canonical ziwei_xiaoxian input contract.
func XiaoxianInputSchema() (json.RawMessage, error) { return atomicInputSchema[XiaoxianInput]() }

// XiaoxianOutputSchema returns the canonical ziwei_xiaoxian output contract.
func XiaoxianOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[XiaoxianOutput]("xiao_xian")
}
