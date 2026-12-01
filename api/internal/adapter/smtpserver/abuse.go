package smtpserver

import (
	"sync"
	"time"
)

// mxAbuseGuard tracks per-IP counters for the inbound MX listener only: a concurrent-connection cap and a directory-harvest defense
// (too many unknown recipients in a rolling window throttles the rest of
// it). This is deliberately separate from the auth-failure-driven ban cache
// — that system must never gate an MX, or a legitimate sending server could
// get banned by a stranger's typo.
type mxAbuseGuard struct {
	mu    sync.Mutex
	conns map[string]int
	rcpt  map[string]*rcptWindow
}

type rcptWindow struct {
	count         int
	windowFrom    time.Time
	throttleUntil time.Time
}

const (
	mxMaxConcurrentConns = 5
	mxMaxRcptFailures    = 10
	mxRcptFailWindow     = 5 * time.Minute
	// mxMaxMessagesPerConn bounds how many DATA transactions one connection
	// may complete before being asked to reconnect — no RFC mandates a
	// number; this is a ceiling against a single hostile connection tying
	// up a worker slot indefinitely with otherwise-legitimate-looking mail.
	mxMaxMessagesPerConn = 50
	// staleEntryAge bounds how long an idle per-IP rcpt-failure entry is
	// kept before a sweep reclaims it, so a stream of one-off prober IPs
	// doesn't grow the map without bound.
	staleEntryAge = 30 * time.Minute
)

func newMXAbuseGuard() *mxAbuseGuard {
	return &mxAbuseGuard{conns: map[string]int{}, rcpt: map[string]*rcptWindow{}}
}

// tryConnect reserves a connection slot for ip. ok is false once
// mxMaxConcurrentConns is already held by that address.
func (g *mxAbuseGuard) tryConnect(ip string) (ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.conns[ip] >= mxMaxConcurrentConns {
		return false
	}
	g.conns[ip]++
	return true
}

// disconnect releases the connection slot reserved by a prior tryConnect.
func (g *mxAbuseGuard) disconnect(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.conns[ip] > 0 {
		g.conns[ip]--
		if g.conns[ip] == 0 {
			delete(g.conns, ip)
		}
	}
}

// throttled reports whether ip is currently serving a 421 throttle window
// from prior directory-harvest probing.
func (g *mxAbuseGuard) throttled(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	w, ok := g.rcpt[ip]
	return ok && !w.throttleUntil.IsZero() && time.Now().Before(w.throttleUntil)
}

// recordRcptFailure counts one unknown-recipient RCPT for ip, opening a
// mxRcptFailWindow-long 421 throttle once mxMaxRcptFailures is exceeded
// within the current window.
func (g *mxAbuseGuard) recordRcptFailure(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	w, ok := g.rcpt[ip]
	if !ok || now.Sub(w.windowFrom) > mxRcptFailWindow {
		w = &rcptWindow{windowFrom: now}
		g.rcpt[ip] = w
	}
	w.count++
	if w.count > mxMaxRcptFailures {
		w.throttleUntil = now.Add(mxRcptFailWindow)
	}
	g.sweepLocked(now)
}

// sweepLocked reclaims rcpt-failure entries that have been idle past
// staleEntryAge. Called with mu already held, piggybacking on the existing
// per-RCPT-failure lock acquisition rather than running its own timer.
func (g *mxAbuseGuard) sweepLocked(now time.Time) {
	for ip, w := range g.rcpt {
		if now.Sub(w.windowFrom) > staleEntryAge {
			delete(g.rcpt, ip)
		}
	}
}
