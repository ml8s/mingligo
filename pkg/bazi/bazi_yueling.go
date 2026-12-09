package bazi

import (
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// YueLingSegmentKind is the half of a solar-term month. The boundary is the
// 中气 (e.g. 午月 is split at 夏至), not an arbitrary calendar midpoint.
type YueLingSegmentKind string

const (
	// YueLingFirstHalf is 节后 to before 中气.
	YueLingFirstHalf YueLingSegmentKind = "first"
	// YueLingSecondHalf is 中气 to before the next 节.
	YueLingSecondHalf YueLingSegmentKind = "second"
)

// YueLingSegment is the natal temporal fact required by classical rules that
// distinguish 上半月/下半月. MonthZhi lets a rule reject a stale/mismatched core.
type YueLingSegment struct {
	MonthZhi     ganzhi.Zhi         `json:"zhi"`
	Kind         YueLingSegmentKind `json:"kind,omitempty"`
	BoundaryTerm string             `json:"boundary_term,omitempty"`
}

// Valid reports whether the fact is complete and belongs to monthZhi.
func (s YueLingSegment) Valid(monthZhi ganzhi.Zhi) bool {
	return s.MonthZhi == monthZhi && (s.Kind == YueLingFirstHalf || s.Kind == YueLingSecondHalf)
}

// resolveYueLingSegment derives the natal month half from true-solar birth
// time. The month itself follows the repository's exact 节 boundary.
func resolveYueLingSegment(instant time.Time) YueLingSegment {
	window, err := tianwen.JieqiMonth(instant, time.UTC)
	if err != nil || window.Index < 0 || window.Index > 11 {
		return YueLingSegment{}
	}
	termIndex := window.Index*2 + 1
	names := tianwen.JieQiNames()
	if termIndex < 0 || termIndex >= len(names) {
		return YueLingSegment{}
	}
	boundary := nearestSolarTerm(instant, termIndex)
	if boundary.IsZero() {
		return YueLingSegment{}
	}
	kind := YueLingFirstHalf
	if !instant.Before(boundary) {
		kind = YueLingSecondHalf
	}
	return YueLingSegment{
		MonthZhi:     ganzhi.Zhi((window.Index+2)%12 + 1),
		Kind:         kind,
		BoundaryTerm: names[termIndex],
	}
}

// nearestSolarTerm finds the requested term among adjacent years so that
// 丑/子 months around the Gregorian year boundary remain exact.
func nearestSolarTerm(instant time.Time, termIndex int) time.Time {
	var nearest time.Time
	for year := instant.Year() - 1; year <= instant.Year()+1; year++ {
		at := tianwen.SolarTermTime(year, tianwen.JieQiLongitudes()[termIndex])
		if nearest.IsZero() || absDuration(instant.Sub(at)) < absDuration(instant.Sub(nearest)) {
			nearest = at
		}
	}
	return nearest
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
