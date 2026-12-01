package smtpserver

import (
	"testing"

	"github.com/emersion/go-smtp"
)

// TestMXSessionRefusesAuth exercises session.Auth/AuthMechanisms directly —
// no DB, no network — so the MX listener's "no AUTH, ever" rule is
// checked independent of whatever a given deployment's TLS/AllowInsecureAuth
// configuration would otherwise let a live protocol test observe.
func TestMXSessionRefusesAuth(t *testing.T) {
	s := &session{srv: &Server{mode: modeMX}}

	if mechs := s.AuthMechanisms(); mechs != nil {
		t.Fatalf("AuthMechanisms() = %v, want nil for the MX listener", mechs)
	}
	if _, err := s.Auth("PLAIN"); err != smtp.ErrAuthUnsupported {
		t.Fatalf("Auth(PLAIN) = %v, want smtp.ErrAuthUnsupported", err)
	}
}

func TestMXAbuseGuardConcurrentConnLimit(t *testing.T) {
	g := newMXAbuseGuard()
	for i := 0; i < mxMaxConcurrentConns; i++ {
		if !g.tryConnect("1.2.3.4") {
			t.Fatalf("connection %d rejected before the cap was reached", i+1)
		}
	}
	if g.tryConnect("1.2.3.4") {
		t.Fatal("connection accepted past mxMaxConcurrentConns")
	}

	g.disconnect("1.2.3.4")
	if !g.tryConnect("1.2.3.4") {
		t.Fatal("connection rejected after a slot was freed by disconnect")
	}
}

func TestMXAbuseGuardConcurrentConnPerIP(t *testing.T) {
	g := newMXAbuseGuard()
	for i := 0; i < mxMaxConcurrentConns; i++ {
		g.tryConnect("1.2.3.4")
	}
	if !g.tryConnect("5.6.7.8") {
		t.Fatal("a different IP was rejected by another address's connection cap")
	}
}

func TestMXAbuseGuardRcptThrottle(t *testing.T) {
	g := newMXAbuseGuard()
	ip := "9.9.9.9"

	for i := 0; i < mxMaxRcptFailures; i++ {
		g.recordRcptFailure(ip)
		if g.throttled(ip) {
			t.Fatalf("throttled after only %d failures, want threshold at %d", i+1, mxMaxRcptFailures)
		}
	}

	g.recordRcptFailure(ip)
	if !g.throttled(ip) {
		t.Fatal("not throttled after exceeding mxMaxRcptFailures")
	}
}

func TestMXAbuseGuardRcptThrottlePerIP(t *testing.T) {
	g := newMXAbuseGuard()
	for i := 0; i <= mxMaxRcptFailures; i++ {
		g.recordRcptFailure("1.1.1.1")
	}
	if !g.throttled("1.1.1.1") {
		t.Fatal("expected 1.1.1.1 to be throttled")
	}
	if g.throttled("2.2.2.2") {
		t.Fatal("a known-good sender from a different IP must not be affected by another IP's throttle")
	}
}

func TestMXAbuseGuardNotThrottledByDefault(t *testing.T) {
	g := newMXAbuseGuard()
	if g.throttled("3.3.3.3") {
		t.Fatal("an IP with no recorded failures must not be throttled")
	}
}
