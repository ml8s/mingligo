// Package tianwen owns tianwen/time wire contracts for the MingliGo HTTP API.
package tianwen

// TimeNowInput requires an IANA timezone; the tool layer never guesses.
type TimeNowInput struct {
	Timezone string `json:"timezone" jsonschema:"IANA timezone, e.g. Asia/Shanghai. Required."`
}

// TimeNowOutput is the canonical clock fact in standard and civil time.
type TimeNowOutput struct {
	LocalStandardTime string `json:"local_standard_time" jsonschema:"当前时区标准时间（无 DST），RFC3339。"`
}
