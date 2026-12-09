package xuankong

import (
	"errors"
	"fmt"

	"github.com/ml8s/mingligo/pkg/fengshui"
)

// ErrInvalidChart marks a non-nil XuanKong chart that is incomplete or
// internally inconsistent. Nil remains the explicit "no chart overlay" input.
var ErrInvalidChart = errors.New("invalid xuankong chart")

func invalidChartf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidChart, fmt.Sprintf(format, args...))
}

func validateFlyingStar(role string, palace int, star fengshui.FlyingStar) error {
	if star.Number < 1 || star.Number > 9 {
		return invalidChartf("palace %d %s has invalid star number %d", palace, role, star.Number)
	}
	want := fengshui.StarByNumber(star.Number)
	if star.Color != want.Color || star.Name != want.Name || star.Element != want.Element {
		return invalidChartf("palace %d %s star %d disagrees with the purple-white table", palace, role, star.Number)
	}
	return nil
}

// Validate checks that a non-nil chart is a complete lower-plate board and can
// therefore be overlaid on a flow-year board.
func (chart *Chart) Validate() error {
	if chart == nil {
		return nil
	}
	if chart.Yun.YunNumber < 1 || chart.Yun.YunNumber > 9 {
		return invalidChartf("yun number %d outside [1,9]", chart.Yun.YunNumber)
	}
	if chart.Yun.YunName != yunNames[chart.Yun.YunNumber] {
		return invalidChartf("yun name %q disagrees with yun number", string(chart.Yun.YunName))
	}
	switch chart.Yun.Yuan {
	case YuanShang, YuanZhong, YuanXia:
	default:
		return invalidChartf("invalid yuan %q", string(chart.Yun.Yuan))
	}
	if chart.Yun.StartYear <= 0 || chart.Yun.EndYear != chart.Yun.StartYear+19 ||
		chart.Yun.Year < chart.Yun.StartYear || chart.Yun.Year > chart.Yun.EndYear {
		return invalidChartf("yun year facts are inconsistent")
	}
	if chart.SitMountain < 0 || chart.SitMountain > 23 || chart.FaceMountain < 0 || chart.FaceMountain > 23 {
		return invalidChartf("sit/face outside [0,23]")
	}
	if (chart.SitMountain+12)%24 != chart.FaceMountain {
		return invalidChartf("sit %d and face %d are not opposite", chart.SitMountain, chart.FaceMountain)
	}
	if chart.ZuoShanName != fengshui.MountainAt(chart.SitMountain).Name ||
		chart.XiangShanName != fengshui.MountainAt(chart.FaceMountain).Name {
		return invalidChartf("mountain names disagree with the 24-mountain table")
	}
	for i, palace := range chart.Palaces {
		if palace.PalaceNum != i+1 {
			return invalidChartf("palace slot %d has palace number %d", i, palace.PalaceNum)
		}
		if err := validateFlyingStar("period", i+1, palace.PeriodStar); err != nil {
			return err
		}
		if err := validateFlyingStar("mountain", i+1, palace.MountainStar); err != nil {
			return err
		}
		if err := validateFlyingStar("facing", i+1, palace.FacingStar); err != nil {
			return err
		}
	}
	if chart.FourSituation.Name == "" {
		return invalidChartf("four-situation fact is empty")
	}
	if len(chart.Provenance) != 5 {
		return invalidChartf("evidence has %d facts, want 5", len(chart.Provenance))
	}
	for _, fact := range chart.Provenance {
		if err := fact.Validate(); err != nil {
			return fmt.Errorf("%w: evidence: %w", ErrInvalidChart, err)
		}
	}
	return nil
}
