// Package tianwen owns tianwen/time wire contracts for the MingliGo HTTP API.
package tianwen

import (
	shared "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
)

// TimeNowInput requires an IANA timezone; the tool layer never guesses.
type TimeNowInput struct {
	Timezone string `json:"timezone" jsonschema:"IANA timezone, e.g. Asia/Shanghai. Required."`
}

// TimeNowOutput is the canonical clock fact in standard and civil time.
type TimeNowOutput struct {
	LocalStandardTime shared.StandardTime `json:"local_standard_time" jsonschema:"当前时区标准时间（无 DST），RFC3339 fixed offset。"`
}
