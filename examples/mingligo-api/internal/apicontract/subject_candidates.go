package apicontract

import (
	"context"
	"fmt"

	tianwencontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/tianwen"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// CalendarKindName selects the calendar of a recorded civil fact.
type (
	// CalendarKindName selects the calendar of a recorded civil fact.
	CalendarKindName = tianwencontract.CalendarKind
	// TianwenSubjectCandidatesLunarInput is a lunar-date input fact.
	TianwenSubjectCandidatesLunarInput = tianwencontract.LunarDate
	// TianwenSubjectCandidatesRangeInput is a time-range input fact.
	TianwenSubjectCandidatesRangeInput = tianwencontract.TimeRange
	// TianwenSubjectCandidatesLongitudeRangeInput is a longitude span.
	TianwenSubjectCandidatesLongitudeRangeInput = tianwencontract.LongitudeRange
	// TianwenSubjectCandidatesInput is the request input of subject_candidates.
	TianwenSubjectCandidatesInput = tianwencontract.CandidatesInput
	// TianwenSubjectCandidateOutput is one subject candidate.
	TianwenSubjectCandidateOutput = tianwencontract.CandidateOutput
	// TianwenSubjectCandidatesOutput is the wire output of subject_candidates.
	TianwenSubjectCandidatesOutput = tianwencontract.CandidatesOutput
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
