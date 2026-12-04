package apicontract

import (
	"context"
	"fmt"

	tianwencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/tianwen"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// Tianwen wire contracts are defined by internal/apicontract/tianwen.
type (
	CalendarKindName                            = tianwencontract.CalendarKind
	TianwenSubjectCandidatesLunarInput          = tianwencontract.LunarDate
	TianwenSubjectCandidatesRangeInput          = tianwencontract.TimeRange
	TianwenSubjectCandidatesLongitudeRangeInput = tianwencontract.LongitudeRange
	TianwenSubjectCandidatesInput               = tianwencontract.CandidatesInput
	TianwenSubjectCandidateOutput               = tianwencontract.CandidateOutput
	TianwenSubjectCandidatesOutput              = tianwencontract.CandidatesOutput
)

// TianwenSubjectCandidates normalizes a time fact into candidates.
func TianwenSubjectCandidates(_ context.Context, input TianwenSubjectCandidatesInput) (TianwenSubjectCandidatesOutput, error) {
	if _, err := ganzhi.EncodeGender(string(input.SubjectGender)); err != nil {
		return TianwenSubjectCandidatesOutput{}, fmt.Errorf("tianwen.subject_candidates: gender: %w", err)
	}
	result, err := tianwen.ResolveStandard(input.ResolveInput())
	if err != nil {
		return TianwenSubjectCandidatesOutput{}, fmt.Errorf("tianwen.subject_candidates: %w", err)
	}
	return tianwencontract.NewCandidatesOutput(input, result), nil
}
