package tianwen

import (
	"sort"
	"time"
)

// SolarTerm is one astronomical solar-term boundary (冬至=270°).
type SolarTerm struct {
	Index int
	Name  string
	At    time.Time
}

// apparentSolarMinutes returns the civil wall-clock minutes used by the legacy
// apparent-solar projection.
func apparentSolarMinutes(t time.Time) float64 {
	return float64(t.Hour()*60 + t.Minute())
}

// solarTermsAround returns the 24 solar terms for the years adjacent to at,
// sorted by boundary instant. The three-year window guarantees that the
// previous and next boundaries exist for any instant inside the middle year.
func solarTermsAround(at time.Time) []SolarTerm {
	terms := make([]SolarTerm, 0, 24*3)
	for year := at.Year() - 1; year <= at.Year()+1; year++ {
		for index, longitude := range jieQiLongitudes {
			terms = append(terms, SolarTerm{
				Index: index,
				Name:  jieQiNames[index],
				At:    SolarTermTime(year, longitude),
			})
		}
	}

	sort.Slice(terms, func(i, j int) bool {
		return terms[i].At.Before(terms[j].At)
	})
	return terms
}
