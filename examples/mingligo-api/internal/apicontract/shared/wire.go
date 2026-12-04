package shared

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalidInput marks request values rejected by the wire-contract mapping
// stage (malformed standard time, disallowed timezones, unknown places).
// The HTTP server classifies it as a client error via errors.Is.
var ErrInvalidInput = errors.New("invalid request input")

// MaxSeriesCount is the unified upper bound for batch time-series queries.
const MaxSeriesCount = 50

// StandardTime is canonical local standard time with an explicit fixed offset.
type StandardTime string

// Longitude is decimal longitude used for true-solar-time corrections.
type Longitude float64

// GenderName is the canonical wire encoding for gender.
type GenderName string

// SeriesCount is the number of consecutive items in a time-series query.
type SeriesCount int

// NatalSubject is the calibrated natal identity produced by subject_candidates.
type NatalSubject struct {
	StandardTime StandardTime `json:"standard_time" jsonschema:"当地标准时间（fixed offset，无 DST），RFC3339 带 offset；来自用户明确事实或 subject_candidates 候选，不得编造。"`
	Longitude    Longitude    `json:"longitude" jsonschema:"地点经度（-180..180）；来自用户确认地点、地点检索结果或既有事实。"`
	Gender       GenderName   `json:"gender" jsonschema:"性别；来自用户明确事实。"`
}

// ParseStandardTime decodes canonical local standard time at the HTTP boundary.
func ParseStandardTime(value StandardTime) (time.Time, *time.Location, error) {
	if strings.HasSuffix(string(value), "-00:00") {
		return time.Time{}, nil, fmt.Errorf(
			"%w: standard_time must use a known RFC3339 offset; -00:00 means unknown offset",
			ErrInvalidInput,
		)
	}
	at, err := time.Parse(time.RFC3339Nano, string(value))
	if err != nil {
		return time.Time{}, nil, fmt.Errorf(
			"%w: standard_time must be RFC3339 with a known offset, got %q: %v",
			ErrInvalidInput, value, err,
		)
	}
	return at, at.Location(), nil
}

// StandardTimeValue formats a time as canonical local standard time.
func StandardTimeValue(at time.Time) StandardTime {
	return StandardTime(at.Format(time.RFC3339Nano))
}

// SeriesCountValue decodes the optional series count with the canonical default.
func SeriesCountValue(count *SeriesCount) int {
	if count == nil {
		return 1
	}
	return int(*count)
}
