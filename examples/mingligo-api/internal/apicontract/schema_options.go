package apicontract

import (
	"fmt"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	bazhaicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazhai"
	bazicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazi"
	citycontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/city"
	ganzhicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ganzhi"
	huanglicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/huangli"
	liuyaocontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/liuyao"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	tianwencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/tianwen"
	xuankongcontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/xuankong"
	ziwicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ziwei"
	"github.com/ml8s/mingligo/pkg/liuyao"
)

// buildSchemaOptions composes the complete API schema vocabulary. Registry
// entries may narrow it into protocol forms such as oneOf and atomic series.
func buildSchemaOptions() *jsonschema.ForOptions {
	options := shared.SchemaOptions()
	ganzhicontract.Add(options)
	tianwencontract.Add(options)
	citycontract.Add(options)
	huanglicontract.Add(options)
	bazhaicontract.Add(options)
	xuankongcontract.Add(options)
	liuyaocontract.Add(options)
	bazicontract.Add(options)
	ziwicontract.Add(options)
	return options
}

var (
	schemaOptionsOnce sync.Once
	schemaOptions     *jsonschema.ForOptions
	schemaOptionsErr  error
)

func cachedSchemaOptions() (*jsonschema.ForOptions, error) {
	schemaOptionsOnce.Do(func() {
		if err := liuyao.Load(); err != nil {
			schemaOptionsErr = fmt.Errorf("load liuyao tables for API contracts: %w", err)
			return
		}
		schemaOptions = buildSchemaOptions()
	})
	return schemaOptions, schemaOptionsErr
}
