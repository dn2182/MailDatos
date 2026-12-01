package queue

import (
	"testing"
	"time"
)

func TestNextDirectAttempt(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		attempts int
		wantWait time.Duration
		giveUp   bool
	}{
		{attempts: 1, wantWait: 1 * time.Minute},
		{attempts: 2, wantWait: 5 * time.Minute},
		{attempts: 3, wantWait: 15 * time.Minute},
		{attempts: 4, wantWait: 1 * time.Hour},
		{attempts: 5, wantWait: 4 * time.Hour},
		{attempts: 6, wantWait: 8 * time.Hour},
		{attempts: 7, wantWait: 16 * time.Hour},
		{attempts: 8, wantWait: 24 * time.Hour},
		{attempts: 9, wantWait: 24 * time.Hour},
		{attempts: 10, giveUp: true},
		{attempts: 11, giveUp: true},
		{attempts: 0, giveUp: true},
	}

	for _, c := range cases {
		gotAt, gotGiveUp := nextDirectAttempt(c.attempts, now)
		if gotGiveUp != c.giveUp {
			t.Errorf("attempts=%d: giveUp = %v, want %v", c.attempts, gotGiveUp, c.giveUp)
			continue
		}
		if c.giveUp {
			continue
		}
		if want := now.Add(c.wantWait); !gotAt.Equal(want) {
			t.Errorf("attempts=%d: nextAttemptAt = %v, want %v", c.attempts, gotAt, want)
		}
	}
}

// TestDirectRetryScheduleTotal pins the ladder's total span to the ratified
// "~3 days / 10 attempts": 9 waits between the 10 attempts.
func TestDirectRetryScheduleTotal(t *testing.T) {
	if len(directRetrySchedule) != maxAttemptsDirect-1 {
		t.Fatalf("schedule has %d entries, want %d (maxAttemptsDirect-1)", len(directRetrySchedule), maxAttemptsDirect-1)
	}

	var total time.Duration
	for _, d := range directRetrySchedule {
		total += d
	}

	// 1m+5m+15m+1h+4h+8h+16h+24h+24h = 77h20m, the "~3 days" the contract
	// describes.
	if total < 70*time.Hour || total > 80*time.Hour {
		t.Errorf("total retry span = %v, want close to ~3 days (70h-80h)", total)
	}
}
