package apicontract

import (
	"context"
	"fmt"
	"time"

	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	tianwencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/tianwen"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// Time wire contracts are defined by internal/apicontract/tianwen.
type (
	// TimeNowInput is the request input of the time_now capability.
	TimeNowInput = tianwencontract.TimeNowInput
	// TimeNowOutput is the wire output of the time_now capability.
	TimeNowOutput = tianwencontract.TimeNowOutput
)

// TimeNow returns the current standard time in the required IANA timezone. The
// process wall clock is never used as an implicit source.
// TimeNowInput is the request input of the timenow capability.
func TimeNow(ctx context.Context, input TimeNowInput) (TimeNowOutput, error) {
	if err := ctx.Err(); err != nil {
		return TimeNowOutput{}, err
	}
	if input.Timezone == "" {
		return TimeNowOutput{}, fmt.Errorf("%w: time.now: timezone is required", shared.ErrInvalidInput)
	}
	zone, err := loadTimezone(input.Timezone)
	if err != nil {
		return TimeNowOutput{}, fmt.Errorf("time.now: %w", err)
	}
	now := time.Now().Round(0).UTC()
	return TimeNowOutput{
		LocalStandardTime: shared.StandardTime(
			tianwen.StandardLocalTime(now, zone).Format(time.RFC3339Nano),
		),
	}, nil
}
