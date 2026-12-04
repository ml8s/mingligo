// Package bazi owns Bazi request and response wire contracts for the MingliGo HTTP API.
package bazi

import (
	natalcontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/natal"
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/bazi"
)

// ChartInput consumes a resolved natal subject.
type ChartInput struct {
	Subject shared.NatalSubject `json:"subject" jsonschema:"schema 合法的出生主体；可来自用户明确事实或用户确认后的 subject_candidates 候选。"`
}

// BondInput requests cross-chart facts for two calibrated natal subjects.
type BondInput struct {
	A BondSideInput `json:"a" jsonschema:"甲方：已归一化的出生主体。"`
	B BondSideInput `json:"b" jsonschema:"乙方：已归一化的出生主体。"`
}

// BondSideInput contains one calibrated natal subject.
type BondSideInput struct {
	Subject shared.NatalSubject `json:"subject" jsonschema:"已归一化的出生主体。"`
}

// Atomic flow-series inputs use the shared canonical natal input groups.
type (
	LiunianInput = natalcontract.SubjectSeriesInput
	LiuyueInput  = natalcontract.SubjectSeriesInput
	LiuriInput   = natalcontract.LocatedSubjectSeriesInput
	LiushiInput  = natalcontract.LocatedSubjectSeriesInput
)

// XiaoyunInput is intentionally separate: count is the maximum virtual age /
// pillar count per school. The response always contains both schools.
type XiaoyunInput struct {
	Subject shared.NatalSubject `json:"subject" jsonschema:"已归一化出生主体。"`
	Count   *shared.SeriesCount `json:"count,omitempty" jsonschema:"每学派小运最大虚岁/柱数；缺省为 1。响应恒为两个学派。"`
}

// Atomic flow-series outputs publish one domain-owned root each.
type (
	LiunianOutput struct {
		LiuNian []bazi.LiuNianOutputView `json:"liu_nian"`
	}
	LiuyueOutput struct {
		LiuYue []bazi.LiuYueOutputView `json:"liu_yue"`
	}
	LiuriOutput struct {
		LiuRi []bazi.LiuRiOutputView `json:"liu_ri"`
	}
	LiushiOutput struct {
		LiuShi []bazi.LiuShiOutputView `json:"liu_shi"`
	}
	XiaoyunOutput struct {
		XiaoYun []bazi.XiaoYunItemView `json:"xiao_yun"`
	}
)
