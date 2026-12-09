package ziwei

import "github.com/ml8s/mingligo/pkg/ganzhi"

// Core is the narrow natal fact set consumed by derived Ziwei methods.
// It intentionally excludes palace projections; derived methods must not take
// the complete chart.
type Core struct {
	Gender    ganzhi.Gender
	NianGan   Gan
	NianZhi   Zhi
	JuShu     JuShu
	BirthYear int
}

// Core projects the chart to the narrow facts consumed by derived methods.
func (c Chart) Core() Core {
	return Core{
		Gender:    c.Gender,
		NianGan:   c.NianGan,
		NianZhi:   c.NianZhi,
		JuShu:     c.JuShu,
		BirthYear: c.BirthYear,
	}
}

// FlowContext carries only the natal facts required by flow month/day/hour
// and annual projection. It prevents derived Ziwei methods from consuming the
// complete Chart.
type FlowContext struct {
	Core            Core
	BirthLunarMonth int
	BirthLunarDay   int
	BirthIsLeap     bool
	ShiZhi          Zhi
	MingGongZhi     Zhi
	SiHuaPalaces    []SiHuaPalaceLink
}

// SiHuaPalaceLink is one value-coded natal transformation anchor. A slice
// keeps FlowContext a value object instead of sharing a mutable map.
type SiHuaPalaceLink struct {
	Star   StarIndex
	Palace GongIndex
}

// FlowContext extracts the narrow facts used by flow methods.
func (c Chart) FlowContext() FlowContext {
	siHuaPalaces := make([]SiHuaPalaceLink, 0, 4)
	for _, palace := range c.GongWei {
		for _, star := range palace.Stars {
			if _, exists := siHuaPalaceIndex(siHuaPalaces, star.Star); !exists {
				siHuaPalaces = append(siHuaPalaces, SiHuaPalaceLink{Star: star.Star, Palace: palace.Index})
			}
		}
	}
	return FlowContext{
		Core:            c.Core(),
		BirthLunarMonth: c.BirthLunarMonth,
		BirthLunarDay:   c.LunarDay,
		BirthIsLeap:     c.BirthIsLeap,
		ShiZhi:          c.ShiZhi,
		MingGongZhi:     c.GongWei[c.MingGong].Zhi,
		SiHuaPalaces:    siHuaPalaces,
	}
}

func siHuaPalaceIndex(links []SiHuaPalaceLink, star StarIndex) (GongIndex, bool) {
	for _, link := range links {
		if link.Star == star {
			return link.Palace, true
		}
	}
	return 0, false
}
