package readiness

import "time"

type Status string

const (
	StatusOK   Status = "ok"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

// Check names — stable identifiers a caller can key off (e.g. the transport
// switch's 409 naming what's missing).
const (
	CheckPort25Egress = "port25_egress"
	CheckPTR          = "ptr_rdns"
	CheckHELOIdentity = "helo_identity"
	CheckMXListener   = "mx_listener"
	CheckBlacklist    = "blacklist"
)

// WarmupNotice is the honest, always-shown IP-warmup warning. No
// warmup automation ships in v1 — the sentence is the whole feature.
const WarmupNotice = "A fresh IP has no reputation: start with low volume, expect greylisting deferrals during warmup (the retry schedule absorbs them), and don't migrate a high-volume domain onto a cold IP on day one."

type Check struct {
	Name   string
	Status Status
	Detail string
}

type Report struct {
	CheckedAt time.Time
	Ready     bool
	Checks    []Check
	Warmup    string
}
