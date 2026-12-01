package response

import "time"

type Status string // @name readiness.Status
const (
	StatusOK   Status = "ok"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

type Check struct {
	Name   string `json:"name"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
} // @name readiness.Check

type ReadinessReport struct {
	CheckedAt time.Time `json:"checked_at"`
	Ready     bool      `json:"ready"`
	Checks    []Check   `json:"checks"`
	Warmup    string    `json:"warmup_notice"`
} // @name readiness.Report
