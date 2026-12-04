package apicontract

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// API wire primitives are aliases to the API contract layer's shared types.
type (
	// Longitude is decimal longitude in [-180,180] for true solar time.
	Longitude = shared.Longitude
	// GenderName is the canonical gender wire name.
	GenderName = shared.GenderName
	// SeriesCount bounds the length of one series request.
	SeriesCount = shared.SeriesCount
	// StandardTime is local standard time (fixed offset, no DST).
	StandardTime = shared.StandardTime
	// NatalSubject is the calibrated natal subject.
	NatalSubject = shared.NatalSubject
)
