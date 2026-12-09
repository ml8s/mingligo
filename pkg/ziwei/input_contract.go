package ziwei

import (
	"errors"
	"fmt"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// ErrInvalidCore marks a narrow Ziwei Core outside the closed domain space.
var ErrInvalidCore = errors.New("invalid ziwei core")

// ErrInvalidFlowContext marks a FlowContext that is incomplete or internally
// inconsistent.
var ErrInvalidFlowContext = errors.New("invalid ziwei flow context")

// ErrInvalidBondSideFacts marks one side of a cross-chart input that cannot be
// projected safely.
var ErrInvalidBondSideFacts = errors.New("invalid ziwei bond side facts")

func invalidf(sentinel error, format string, args ...any) error {
	return fmt.Errorf("%w: %s", sentinel, fmt.Sprintf(format, args...))
}

// Validate checks the narrow natal facts consumed by Ziwei derived methods.
func (core Core) Validate() error {
	if err := core.Gender.Validate(); err != nil {
		return fmt.Errorf("%w: gender: %w", ErrInvalidCore, err)
	}
	if err := core.NianGan.Validate(); err != nil {
		return fmt.Errorf("%w: nian gan: %w", ErrInvalidCore, err)
	}
	if err := core.NianZhi.Validate(); err != nil {
		return fmt.Errorf("%w: nian zhi: %w", ErrInvalidCore, err)
	}
	if core.JuShu < JuWater || core.JuShu > JuFire {
		return invalidf(ErrInvalidCore, "ju shu %d outside [%d,%d]", int(core.JuShu), int(JuWater), int(JuFire))
	}
	if core.BirthYear < 1900 || core.BirthYear > 2100 {
		return invalidf(ErrInvalidCore, "birth year %d outside [1900,2100]", core.BirthYear)
	}
	return nil
}

// Validate checks a FlowContext's natal facts and period-selection anchors.
func (ctx FlowContext) Validate() error {
	if err := ctx.Core.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFlowContext, err)
	}
	if ctx.BirthLunarMonth < 1 || ctx.BirthLunarMonth > 12 {
		return invalidf(ErrInvalidFlowContext, "birth lunar month %d outside [1,12]", ctx.BirthLunarMonth)
	}
	if ctx.BirthLunarDay < 1 || ctx.BirthLunarDay > 30 {
		return invalidf(ErrInvalidFlowContext, "birth lunar day %d outside [1,30]", ctx.BirthLunarDay)
	}
	if err := ctx.ShiZhi.Validate(); err != nil {
		return fmt.Errorf("%w: birth shichen: %w", ErrInvalidFlowContext, err)
	}
	if err := ctx.MingGongZhi.Validate(); err != nil {
		return fmt.Errorf("%w: ming-gong zhi: %w", ErrInvalidFlowContext, err)
	}
	if len(ctx.SiHuaPalaces) == 0 {
		return invalidf(ErrInvalidFlowContext, "SiHuaPalaces is empty")
	}
	for _, link := range ctx.SiHuaPalaces {
		if _, ok := starNames[link.Star]; !ok {
			return invalidf(ErrInvalidFlowContext, "unknown transformed star %d", int(link.Star))
		}
		if link.Palace < 0 || link.Palace > 11 {
			return invalidf(ErrInvalidFlowContext, "star %d has palace %d outside [0,11]", int(link.Star), int(link.Palace))
		}
	}
	return nil
}

// Validate checks that both sides of a bond can be read as a complete twelve
// palace chart projection.
func (facts BondSideFacts) Validate() error {
	if err := facts.NianGan.Validate(); err != nil {
		return fmt.Errorf("%w: nian gan: %w", ErrInvalidBondSideFacts, err)
	}
	for i, palace := range facts.Palaces {
		if palace.Label != gongLabels[i] {
			return invalidf(ErrInvalidBondSideFacts, "palace %d label %q, want %q", i, palace.Label, gongLabels[i])
		}
		gan, err := ganzhi.EncodeGan(palace.Gan)
		if err != nil {
			return fmt.Errorf("%w: palace %d gan: %w", ErrInvalidBondSideFacts, i, err)
		}
		if err := gan.Validate(); err != nil {
			return fmt.Errorf("%w: palace %d gan: %w", ErrInvalidBondSideFacts, i, err)
		}
		zhi, err := ganzhi.EncodeZhi(palace.Zhi)
		if err != nil {
			return fmt.Errorf("%w: palace %d zhi: %w", ErrInvalidBondSideFacts, i, err)
		}
		if err := zhi.Validate(); err != nil {
			return fmt.Errorf("%w: palace %d zhi: %w", ErrInvalidBondSideFacts, i, err)
		}
		majorCount := 0
		for _, star := range palace.Stars {
			if star.Name == "" {
				return invalidf(ErrInvalidBondSideFacts, "palace %d has an unnamed star", i)
			}
			if star.IsMajor {
				majorCount++
			}
		}
		switch majorCount {
		case 0:
			if palace.MajorState != string(majorStarNone) {
				return invalidf(ErrInvalidBondSideFacts, "palace %d has 0 major stars but state %q", i, palace.MajorState)
			}
		case 1:
			if palace.MajorState != string(majorStarSingle) {
				return invalidf(ErrInvalidBondSideFacts, "palace %d has 1 major star but state %q", i, palace.MajorState)
			}
		default:
			if palace.MajorState != string(majorStarMulti) {
				return invalidf(ErrInvalidBondSideFacts, "palace %d has %d major stars but state %q", i, majorCount, palace.MajorState)
			}
		}
	}
	return nil
}
