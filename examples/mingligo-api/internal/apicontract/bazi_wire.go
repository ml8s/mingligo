package apicontract

import (
	bazicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/bazi"
)

// BaziChartInput is the request input of the bazi_chart capability.
type (
	// BaziChartInput is the request input of the bazi_chart capability.
	BaziChartInput = bazicontract.ChartInput
	// BaziBondInput is the request input of the bazi_bond capability.
	BaziBondInput = bazicontract.BondInput
	// BaziBondSideInput is one side's subject of the bazi_bond capability.
	BaziBondSideInput = bazicontract.BondSideInput
)
