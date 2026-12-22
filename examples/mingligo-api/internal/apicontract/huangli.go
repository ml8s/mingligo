package apicontract

import (
	"context"
	"fmt"

	huanglicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/huangli"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/huangli"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// HuangliDaysInput is the request input of the huangli_days capability.
type (
	// HuangliDaysInput is the request input of the huangli_days capability.
	HuangliDaysInput = huanglicontract.DaysInput
	// HuangliDaysOutput is the wire output of the huangli_days capability.
	HuangliDaysOutput = huanglicontract.DaysOutput
)

// HuangliDays returns almanac facts for consecutive dates.
// HuangliDaysInput is the request input of the huanglidays capability.
func HuangliDays(_ context.Context, input HuangliDaysInput) (HuangliDaysOutput, error) {
	standard, loc, err := shared.ParseStandardTime(input.StandardTime)
	if err != nil {
		return HuangliDaysOutput{}, fmt.Errorf("huangli.days: %w", err)
	}
	start := tianwen.StandardDate(standard, loc)
	count := int(input.Count)
	// 边界由 HuangliCount 的 schema 约束保证（1-30）；此处不再静默修正。

	days := make([]huangli.DayView, 0, count)
	for i := 0; i < count; i++ {
		date := start.AddDays(i)
		entry, err := huangli.QueryDate(date, string(input.Event))
		if err != nil {
			return HuangliDaysOutput{}, fmt.Errorf("huangli.days: %w", err)
		}
		dayView, err := entry.View()
		if err != nil {
			return HuangliDaysOutput{}, fmt.Errorf("huangli.days: %w", err)
		}
		days = append(days, dayView)
	}
	return HuangliDaysOutput{Days: days}, nil
}
