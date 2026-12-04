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

// LiunianInput is the request input of the bazi_liunian capability; its
// siblings reuse the same canonical natal groups.
type (
	// LiunianInput is the request input of the bazi_liunian capability.
	LiunianInput = natalcontract.SubjectSeriesInput
	// LiuyueInput is the request input of the bazi_liuyue capability.
	LiuyueInput = natalcontract.SubjectSeriesInput
	// LiuriInput is the request input of the bazi_liuri capability.
	LiuriInput = natalcontract.LocatedSubjectSeriesInput
	// LiushiInput is the request input of the bazi_liushi capability.
	LiushiInput = natalcontract.LocatedSubjectSeriesInput
)

// XiaoyunInput is intentionally separate: count is the maximum virtual age /
// pillar count per school. The response always contains both schools.
type XiaoyunInput struct {
	Subject shared.NatalSubject `json:"subject" jsonschema:"已归一化出生主体。"`
	Count   *shared.SeriesCount `json:"count,omitempty" jsonschema:"每学派小运最大虚岁/柱数；缺省为 1。响应恒为两个学派。"`
}

// LiunianOutput is the wire output of the bazi_liunian capability; its
// siblings publish one domain-owned root each.
type (
	LiunianOutput struct {
		LiuNian []bazi.LiuNianOutputView `json:"liu_nian"`
	}
	// LiuyueOutput is the wire output of the bazi_liuyue capability.
	LiuyueOutput struct {
		LiuYue []bazi.LiuYueOutputView `json:"liu_yue"`
	}
	// LiuriOutput is the wire output of the bazi_liuri capability.
	LiuriOutput struct {
		LiuRi []bazi.LiuRiOutputView `json:"liu_ri"`
	}
	// LiushiOutput is the wire output of the bazi_liushi capability.
	LiushiOutput struct {
		LiuShi []bazi.LiuShiOutputView `json:"liu_shi"`
	}
	// XiaoyunOutput is the wire output of the bazi_xiaoyun capability.
	XiaoyunOutput struct {
		XiaoYun []bazi.XiaoYunItemView `json:"xiao_yun"`
	}
)
