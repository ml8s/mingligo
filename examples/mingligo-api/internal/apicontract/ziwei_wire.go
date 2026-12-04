package apicontract

import (
	ziwicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ziwei"
)

// Ziwei atomic wire contracts are defined by internal/apicontract/ziwei.
type (
	ZiweiChartInput = ziwicontract.ChartInput
	ZiweiBondSide   = ziwicontract.BondSide
	ZiweiBondInput  = ziwicontract.BondInput
)
