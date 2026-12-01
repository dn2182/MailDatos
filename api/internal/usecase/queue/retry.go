package queue

import "time"

// maxAttemptsDirect and directRetrySchedule implement the direct-mode
// retry ladder: 1m, 5m, 15m, 1h, 4h, 8h, 16h, 24h, 24h between
// attempts 1..9, giving up at attempt 10 (~3 days total). Resend rows keep
// maxAttemptsResend (5) untouched.
const (
	maxAttemptsResend = 5
	maxAttemptsDirect = 10
)

var directRetrySchedule = []time.Duration{
	1 * time.Minute,
	5 * time.Minute,
	15 * time.Minute,
	1 * time.Hour,
	4 * time.Hour,
	8 * time.Hour,
	16 * time.Hour,
	24 * time.Hour,
	24 * time.Hour,
}

// nextDirectAttempt returns when a direct-transport message with deferred
// recipients should next be attempted, given the attempt count already
// recorded on the claimed row (incremented by sp_outbound_claim_batch on
// this very claim). giveUp is true once the schedule is exhausted, at which
// point remaining deferred recipients convert to bounced.
func nextDirectAttempt(attempts int, now time.Time) (nextAttemptAt time.Time, giveUp bool) {
	if attempts < 1 || attempts > len(directRetrySchedule) {
		return time.Time{}, true
	}
	return now.Add(directRetrySchedule[attempts-1]), false
}
