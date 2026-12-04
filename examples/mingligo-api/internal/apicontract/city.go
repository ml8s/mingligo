package apicontract

import (
	"context"
	"fmt"

	citycontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/city"
	"github.com/ml8s/mingligo/pkg/city"
)

// City wire contracts are defined by internal/apicontract/city.
type (
	CityInfoInput            = citycontract.Input
	CityLevelName            = citycontract.LevelName
	CityLongitudeRangeOutput = citycontract.LongitudeRangeOutput
	CityCandidateOutput      = citycontract.CandidateOutput
	CityInfoOutput           = citycontract.Output
)

// CityInfo resolves a place name against the embedded table and returns city
// info candidates. It never calls external geocoding: empty results mean the
// place is not in the table.
func CityInfo(ctx context.Context, input CityInfoInput) (CityInfoOutput, error) {
	candidates, err := city.ResolveCandidates(ctx, string(input.City))
	if err != nil {
		return CityInfoOutput{}, err
	}
	if len(candidates) == 0 {
		return CityInfoOutput{}, fmt.Errorf(
			"city: 未找到 %q；请尝试附近大城市，或直接提供经纬度和 IANA 时区", input.City)
	}
	out := CityInfoOutput{Candidates: make([]CityCandidateOutput, 0, len(candidates))}
	for _, candidate := range candidates {
		out.Candidates = append(out.Candidates, cityCandidateOutput(candidate, input.Locale))
	}
	return out, nil
}

func cityCandidateOutput(candidate city.Candidate, locale string) CityCandidateOutput {
	item := CityCandidateOutput{
		Name:      localizedCityValue(candidate.Name, candidate.Names, locale),
		Region:    localizedCityValue(candidate.Region, candidate.RegionNames, locale),
		City:      candidate.City,
		Country:   localizedCityValue(candidate.Country, candidate.RegionNames, locale),
		Level:     CityLevelName(candidate.Level),
		Longitude: candidate.Longitude,
		Latitude:  candidate.Latitude,
		Timezone:  candidate.Timezone,
	}
	if candidate.BBox != nil {
		item.LongitudeRange = &CityLongitudeRangeOutput{
			West: candidate.BBox.West,
			East: candidate.BBox.East,
		}
	}
	return item
}

func localizedCityValue(fallback string, names map[string]string, locale string) string {
	switch locale {
	case "zh-Hans", "zh-Hant", "en":
		if value := names[locale]; value != "" {
			return value
		}
	}
	return fallback
}
