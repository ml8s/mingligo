package bazi

import (
	"errors"
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// Core is the narrow natal fact set consumed by derived Bazi methods.
// It intentionally excludes derived chart projections; only the facts needed
// to place a flow period or compare two natal subjects are carried forward.
type Core struct {
	Pillars        [4]ganzhi.Zhu
	NaYin          [4]string
	DaYun          *DaYun
	Gender         ganzhi.Gender
	BirthYear      int
	YueLingSegment YueLingSegment
}

// ErrInvalidCore marks a Core whose facts are outside the closed Bazi domain
// or whose projections disagree with the four pillars.
var ErrInvalidCore = errors.New("invalid bazi core")

func invalidCoref(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidCore, fmt.Sprintf(format, args...))
}

// Validate checks the natal facts that every derived method may rely on.
// DaYun remains optional because chart reconstruction and bond facts can be
// exercised before a 10-year sequence is selected.
func (core Core) Validate() error {
	if err := core.Gender.Validate(); err != nil {
		return fmt.Errorf("%w: gender: %w", ErrInvalidCore, err)
	}
	if core.BirthYear < 1900 || core.BirthYear > 2100 {
		return invalidCoref("birth year %d outside [1900,2100]", core.BirthYear)
	}
	for i, pillar := range core.Pillars {
		if err := pillar.Gan.Validate(); err != nil {
			return fmt.Errorf("%w: pillar %d gan: %w", ErrInvalidCore, i, err)
		}
		if err := pillar.Zhi.Validate(); err != nil {
			return fmt.Errorf("%w: pillar %d zhi: %w", ErrInvalidCore, i, err)
		}
		want := ganzhi.NayinLabel(pillar.Gan, pillar.Zhi)
		if core.NaYin[i] != want {
			return invalidCoref("pillar %d nayin=%q, want %q", i, core.NaYin[i], want)
		}
	}
	if !core.YueLingSegment.Valid(core.Pillars[1].Zhi) {
		return invalidCoref("yue-ling segment does not match month branch %d", int(core.Pillars[1].Zhi))
	}
	return nil
}

// ValidateForFlow additionally requires the 10-year sequence used to resolve
// flow-year and flow-period references.
func (core Core) ValidateForFlow() error {
	if err := core.Validate(); err != nil {
		return err
	}
	if core.DaYun == nil {
		return invalidCoref("DaYun is required by flow projections")
	}
	if err := core.DaYun.Validate(); err != nil {
		return fmt.Errorf("%w: DaYun: %w", ErrInvalidCore, err)
	}
	return nil
}

// ToBazi reduces the natal core to its four pillars.
func (core Core) ToBazi() ganzhi.Bazi {
	return ganzhi.Bazi{
		Nian: core.Pillars[0],
		Yue:  core.Pillars[1],
		Ri:   core.Pillars[2],
		Shi:  core.Pillars[3],
	}
}

// Core projects the chart back to the narrow fact set consumed by
// derived methods. The DaYun pointer is shared; derived methods treat it as
// read-only input.
func (c Chart) Core() Core {
	core := Core{
		Pillars:        [4]ganzhi.Zhu{c.Nian.Zhu, c.Yue.Zhu, c.Ri.Zhu, c.Shi.Zhu},
		NaYin:          c.NaYinArray(),
		Gender:         c.Gender,
		BirthYear:      c.BirthYear,
		YueLingSegment: c.YueLingSegment,
	}
	core.DaYun = c.DaYun.Clone()
	return core
}

// Clone returns a deep copy so callers cannot mutate the source chart's DaYun
// through a shared pointer.
func (core Core) Clone() Core {
	out := core
	if core.DaYun != nil {
		dayun := *core.DaYun
		dayun.Steps = append([]DaYunStep(nil), core.DaYun.Steps...)
		for i, step := range dayun.Steps {
			dayun.Steps[i] = step.Clone()
		}
		out.DaYun = &dayun
	}
	return out
}

func computeCore(gt time.Time, _ time.Time, bz ganzhi.Bazi, gender ganzhi.Gender) (Core, error) {
	core := Core{
		Pillars:        bz.Slice(),
		NaYin:          computeNaYin(bz),
		DaYun:          computeDaYun(gt, bz, gender),
		Gender:         gender,
		BirthYear:      gt.Year(),
		YueLingSegment: resolveYueLingSegment(gt),
	}
	if err := core.Validate(); err != nil {
		return Core{}, err
	}
	return core, nil
}
