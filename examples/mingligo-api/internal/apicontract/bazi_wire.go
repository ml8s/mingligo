package apicontract

import (
	bazicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazi"
)

// Bazi atomic wire contracts are defined by internal/apicontract/bazi.
type (
	BaziChartInput    = bazicontract.ChartInput
	BaziBondInput     = bazicontract.BondInput
	BaziBondSideInput = bazicontract.BondSideInput
)
