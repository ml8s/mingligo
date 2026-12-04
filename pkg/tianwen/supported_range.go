package tianwen

import (
	"fmt"
	"time"
)

// 历法保证范围：与仓库文档一致（1900–2100）。范围外的历法、时区与符号表
// 不保证兼容，入口必须显式拒绝而不是静默外推。
const (
	MinSupportedYear = 1900
	MaxSupportedYear = 2100
)

// CheckSupportedTime rejects instants outside the guaranteed calendar range.
// It uses the instant's own location, so a civil year near the boundary is
// judged by the observer's calendar, not by UTC.
func CheckSupportedTime(t time.Time) error {
	year := t.Year()
	if year < MinSupportedYear || year > MaxSupportedYear {
		return fmt.Errorf(
			"year %d outside supported calendar range [%d,%d]",
			year, MinSupportedYear, MaxSupportedYear,
		)
	}
	return nil
}
