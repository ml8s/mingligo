package apicontract

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// API wire primitives are aliases to the API contract layer's shared types.
type (
	Longitude    = shared.Longitude
	GenderName   = shared.GenderName
	SeriesCount  = shared.SeriesCount
	StandardTime = shared.StandardTime
	NatalSubject = shared.NatalSubject
)
