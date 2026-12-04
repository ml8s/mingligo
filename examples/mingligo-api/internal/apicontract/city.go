package apicontract

import (
	"context"
	"fmt"

	citycontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/city"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/city"
)

// CityInfoInput is the request input of the city_info capability.
type (
	// CityInfoInput is the request input of the city_info capability.
	CityInfoInput = citycontract.Input
	// CityLevelName is the administrative level label of a candidate.
	CityLevelName = citycontract.LevelName
	// CityLongitudeRangeOutput is the east-west extent of a place.
	CityLongitudeRangeOutput = citycontract.LongitudeRangeOutput
	// CityCandidateOutput is one place candidate.
	CityCandidateOutput = citycontract.CandidateOutput
	// CityInfoOutput is the wire output of the city_info capability.
	CityInfoOutput = citycontract.Output
)

// CityInfo resolves a place name against the embedded table and returns city
// info candidates. It never calls external geocoding: empty results mean the
// place is not in the table.
// CityInfoInput is the request input of the cityinfo capability.
func CityInfo(ctx context.Context, input CityInfoInput) (CityInfoOutput, error) {
	candidates, err := city.ResolveCandidates(ctx, string(input.City))
	if err != nil {
		return CityInfoOutput{}, err
	}
	if len(candidates) == 0 {
		return CityInfoOutput{}, fmt.Errorf(
			"%w: city: 未找到 %q；请尝试附近大城市，或直接提供经纬度和 IANA 时区",
			shared.ErrInvalidInput, input.City)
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
