// Package bazhai owns Bazhai wire contracts for the MingliGo HTTP API.
package bazhai

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// EightGuaName is a canonical trigram name.
type EightGuaName string

// SubjectInput is the minimal calibrated identity used by Bazhai. It does not
// carry longitude because Bazhai does not use local apparent solar time.
type SubjectInput struct {
	StandardTime shared.StandardTime `json:"standard_time" jsonschema:"出生年代表标准时间（无 DST），RFC3339 带 offset；用于立春年界。"`
	Gender       shared.GenderName   `json:"gender" jsonschema:"性别。"`
}

// ChartInput consumes the Bazhai subject.
type ChartInput struct {
	Subject SubjectInput `json:"subject" jsonschema:"八宅命卦主体。"`
}

// LayoutInput requests door, master bedroom, and stove assessments.
type LayoutInput struct {
	MingGua   EightGuaName `json:"ming_gua" jsonschema:"命卦。"`
	DoorGua   EightGuaName `json:"men_gua" jsonschema:"门卦。"`
	MasterGua EightGuaName `json:"master_gua" jsonschema:"主卧卦。"`
	StoveGua  EightGuaName `json:"stove_gua" jsonschema:"灶卦。"`
}
