// Package ziwei owns Ziwei request and response wire contracts for the MingliGo HTTP API.
package ziwei

import (
	natalcontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/natal"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/ziwei"
)

// ChartInput consumes a resolved natal subject.
type ChartInput struct {
	Subject shared.NatalSubject `json:"subject" jsonschema:"已归一化的出生主体。"`
}

// BondSide contains one calibrated natal subject.
type BondSide struct {
	Subject shared.NatalSubject `json:"subject" jsonschema:"已归一化的出生主体。"`
}

// BondInput requests cross-chart facts for two subjects.
type BondInput struct {
	A BondSide `json:"a" jsonschema:"甲方：已归一化的出生主体。"`
	B BondSide `json:"b" jsonschema:"乙方：已归一化的出生主体。"`
}

// Atomic flow-series inputs use the shared canonical natal input groups.
type (
	LiunianInput = natalcontract.SubjectSeriesInput
	LiuyueInput  = natalcontract.SubjectSeriesInput
	LiuriInput   = natalcontract.SubjectSeriesInput
	LiushiInput  = natalcontract.LocatedSubjectSeriesInput
)

// Atomic flow-series outputs publish one domain-owned root each.
type (
	LiunianOutput struct {
		LiuNian []ziwei.LiuNianOutputView `json:"liu_nian"`
	}
	LiuyueOutput struct {
		LiuYue []ziwei.LiuYueOutputView `json:"liu_yue"`
	}
	LiuriOutput struct {
		LiuRi []ziwei.LiuRiOutputView `json:"liu_ri"`
	}
	LiushiOutput struct {
		LiuShi []ziwei.LiuShiOutputView `json:"liu_shi"`
	}
)
