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

// LiunianInput, LiuyueInput, LiuriInput, and LiushiInput reuse the shared
// canonical natal input groups for atomic flow-series inputs.
type (
	// LiunianInput is the request input of the ziwei_liunian capability.
	LiunianInput = natalcontract.SubjectSeriesInput
	// LiuyueInput is the request input of the ziwei_liuyue capability.
	LiuyueInput = natalcontract.SubjectSeriesInput
	// LiuriInput is the request input of the ziwei_liuri capability.
	LiuriInput = natalcontract.SubjectSeriesInput
	// LiushiInput is the request input of the ziwei_liushi capability.
	LiushiInput = natalcontract.LocatedSubjectSeriesInput
	// XiaoxianInput is the request input of the ziwei_xiaoxian capability.
	XiaoxianInput = natalcontract.SubjectSeriesInput
)

// LiunianOutput and the sibling outputs publish one domain-owned root each.
type (
	LiunianOutput struct {
		LiuNian []ziwei.LiuNianOutputView `json:"liu_nian"`
	}
	// LiuyueOutput is the wire output of the ziwei_liuyue capability.
	LiuyueOutput struct {
		LiuYue []ziwei.LiuYueOutputView `json:"liu_yue"`
	}
	// LiuriOutput is the wire output of the ziwei_liuri capability.
	LiuriOutput struct {
		LiuRi []ziwei.LiuRiOutputView `json:"liu_ri"`
	}
	// LiushiOutput is the wire output of the ziwei_liushi capability.
	LiushiOutput struct {
		LiuShi []ziwei.LiuShiOutputView `json:"liu_shi"`
	}
	// XiaoxianOutput is the wire output of the ziwei_xiaoxian capability.
	XiaoxianOutput struct {
		XiaoXian []ziwei.XiaoXianOutputView `json:"xiao_xian"`
	}
)
