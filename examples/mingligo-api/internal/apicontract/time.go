package apicontract

import (
	"context"
	"fmt"
	"time"

	tianwencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/tianwen"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// Time wire contracts are defined by internal/apicontract/tianwen.
type (
	TimeNowInput  = tianwencontract.TimeNowInput
	TimeNowOutput = tianwencontract.TimeNowOutput
)

// TimeNow returns the current standard time in the required IANA timezone. The
// process wall clock is never used as an implicit source.
func TimeNow(ctx context.Context, input TimeNowInput) (TimeNowOutput, error) {
	if err := ctx.Err(); err != nil {
		return TimeNowOutput{}, err
	}
	if input.Timezone == "" {
		return TimeNowOutput{}, fmt.Errorf("time.now: timezone is required")
	}
	zone, err := loadTimezone(input.Timezone)
	if err != nil {
		return TimeNowOutput{}, fmt.Errorf("time.now: %w", err)
	}
	now := time.Now().Round(0).UTC()
	return TimeNowOutput{
		LocalStandardTime: tianwen.StandardLocalTime(now, zone).Format(time.RFC3339Nano),
	}, nil
}
