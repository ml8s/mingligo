package qimen

import "time"

// BirthDatePrecision selects the birth-date precision a 拆补 method needs.
type BirthDatePrecision string

// BirthDateMoment marks the precise-moment (时辰级) birth precision.
const (
	BirthDateMoment BirthDatePrecision = "moment"
)

// BirthDate is the optional 年命 input. The wire layer supplies an exact
// instant, so the 立春 year boundary is resolved without a date-only fallback.
type BirthDate struct {
	Time      time.Time
	Precision BirthDatePrecision
	Has       bool
}
