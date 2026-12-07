package apicontract

import (
	ziwicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ziwei"
)

// ZiweiChartInput is the request input of the ziwei_chart capability.
type (
	// ZiweiChartInput is the request input of the ziwei_chart capability.
	ZiweiChartInput = ziwicontract.ChartInput
	// ZiweiBondSide is one side's subject of the ziwei_bond capability.
	ZiweiBondSide = ziwicontract.BondSide
	// ZiweiBondInput is the request input of the ziwei_bond capability.
	ZiweiBondInput = ziwicontract.BondInput
	// ZiweiXiaoxianInput is the request input of the ziwei_xiaoxian capability.
	ZiweiXiaoxianInput = ziwicontract.XiaoxianInput
)
