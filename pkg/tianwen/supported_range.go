package tianwen

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// 历法保证范围：与仓库文档一致（1900–2100）。范围外的历法、时区与符号表
// 不保证兼容，入口必须显式拒绝而不是静默外推。
const (
	MinSupportedYear = 1900
	MaxSupportedYear = 2100
)

// ErrUnsupportedTime marks instants outside the guaranteed calendar range.
// Callers classify it with errors.Is to distinguish client input errors from
// internal failures.
var ErrUnsupportedTime = errors.New("instant outside supported calendar range")

// ErrInvalidLongitude marks longitude values outside [-180,180] or non-finite.
var ErrInvalidLongitude = errors.New("longitude outside [-180,180]")

// ErrInvalidDate marks civil dates that do not exist on the Gregorian calendar.
var ErrInvalidDate = errors.New("invalid civil date")

// CheckLongitude rejects longitudes outside the signed-degree range and
// non-finite values. It is the single validation point shared by every
// domain entry that takes a longitude.
func CheckLongitude(longitude float64) error {
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return fmt.Errorf("%w: got %v", ErrInvalidLongitude, longitude)
	}
	return nil
}

// CheckSupportedTime rejects instants outside the guaranteed calendar range.
// It uses the instant's own location, so a civil year near the boundary is
// judged by the observer's calendar, not by UTC.
func CheckSupportedTime(t time.Time) error {
	year := t.Year()
	if year < MinSupportedYear || year > MaxSupportedYear {
		return fmt.Errorf(
			"%w: year %d outside [%d,%d]",
			ErrUnsupportedTime,
			year, MinSupportedYear, MaxSupportedYear,
		)
	}
	return nil
}
