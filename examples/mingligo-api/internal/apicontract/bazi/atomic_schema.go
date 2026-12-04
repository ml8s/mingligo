package bazi

import (
	"encoding/json"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/bazi"
)

func atomicInputSchema[T any]() (json.RawMessage, error) {
	return shared.AtomicInputSchema[T](SchemaOptions())
}

func atomicOutputSchema[T any](rootName string, minItems, maxItems int) (json.RawMessage, error) {
	return shared.SeriesOutputSchema[T](SchemaOptions(), rootName, minItems, maxItems)
}

// LiunianInputSchema returns the canonical bazi_liunian input contract.
func LiunianInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiunianInput]() }

// LiunianOutputSchema returns the canonical bazi_liunian output contract.
func LiunianOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiunianOutput]("liu_nian", 1, bazi.MaxSeriesCount)
}

// LiuyueInputSchema returns the canonical bazi_liuyue input contract.
func LiuyueInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiuyueInput]() }

// LiuyueOutputSchema returns the canonical bazi_liuyue output contract.
func LiuyueOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiuyueOutput]("liu_yue", 1, bazi.MaxSeriesCount)
}

// LiuriInputSchema returns the canonical bazi_liuri input contract.
func LiuriInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiuriInput]() }

// LiuriOutputSchema returns the canonical bazi_liuri output contract.
func LiuriOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiuriOutput]("liu_ri", 1, bazi.MaxSeriesCount)
}

// LiushiInputSchema returns the canonical bazi_liushi input contract.
func LiushiInputSchema() (json.RawMessage, error) { return atomicInputSchema[LiushiInput]() }

// LiushiOutputSchema returns the canonical bazi_liushi output contract.
func LiushiOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[LiushiOutput]("liu_shi", 1, bazi.MaxSeriesCount)
}

// XiaoyunInputSchema returns the canonical bazi_xiaoyun input contract.
func XiaoyunInputSchema() (json.RawMessage, error) { return atomicInputSchema[XiaoyunInput]() }

// XiaoyunOutputSchema returns the canonical bazi_xiaoyun output contract.
func XiaoyunOutputSchema() (json.RawMessage, error) {
	return atomicOutputSchema[XiaoyunOutput]("xiao_yun", 2, 2)
}
