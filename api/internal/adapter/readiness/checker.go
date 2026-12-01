// Package readiness checks network and DNS prerequisites for direct delivery.
package readiness

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/dn2182/MailDatos/api/internal/domain/readiness"
)

type Status = readiness.Status
type Report = readiness.Report
type Check = readiness.Check

const (
	StatusOK          = readiness.StatusOK
	StatusWarn        = readiness.StatusWarn
	StatusFail        = readiness.StatusFail
	CheckPort25Egress = readiness.CheckPort25Egress
	CheckPTR          = readiness.CheckPTR
	CheckHELOIdentity = readiness.CheckHELOIdentity
	CheckMXListener   = readiness.CheckMXListener
	CheckBlacklist    = readiness.CheckBlacklist
	WarmupNotice      = readiness.WarmupNotice
)

var resolver = &net.Resolver{}

// wellKnownMXHosts are dialed for the egress probe — any single success
// means outbound 25 is open. All three are Gmail's own inbound MX, which is
// stable and always listening, so the probe doesn't depend on a third party
// being reachable for reasons unrelated to the operator's own egress.
var wellKnownMXHosts = []string{
	"gmail-smtp-in.l.google.com:25",
	"alt1.gmail-smtp-in.l.google.com:25",
	"alt2.gmail-smtp-in.l.google.com:25",
}

// blacklistZones is the advisory DNSBL list — a courtesy check, not
// monitoring; public mirrors rate-limit and Spamhaus requires registration
// for volume, so this never blocks the switch.
var blacklistZones = []string{
	"zen.spamhaus.org",
	"b.barracudacentral.org",
	"bl.spamcop.net",
}

// Run executes the direct-delivery checks and returns the combined report. Ready gates
// the transport switch: true only when the four blocking checks (egress,
// PTR, HELO identity, MX listener) all pass. The blacklist check and the
// warmup notice never affect Ready.
func Run(ctx context.Context, publicIP, heloName, mxAddr string) Report {
	checks := []Check{
		checkPort25Egress(ctx),
		checkPTR(ctx, publicIP, heloName),
		checkHELOIdentity(ctx, publicIP, heloName),
		checkMXListener(ctx, mxAddr),
		checkBlacklist(ctx, publicIP),
	}

	ready := true
	for _, c := range checks {
		if c.Name != CheckBlacklist && c.Status == StatusFail {
			ready = false
		}
	}

	return Report{
		CheckedAt: time.Now().UTC(),
		Ready:     ready,
		Checks:    checks,
		Warmup:    WarmupNotice,
	}
}

// checkPort25Egress dials well-known MX hosts on port 25; any success means
// outbound 25 is open. Many clouds (default AWS, GCP, Hetzner new accounts,
// all residential) block it.
func checkPort25Egress(ctx context.Context) Check {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	var lastErr error
	for _, host := range wellKnownMXHosts {
		conn, err := dialer.DialContext(ctx, "tcp", host)
		if err == nil {
			conn.Close()
			return Check{Name: CheckPort25Egress, Status: StatusOK, Detail: fmt.Sprintf("outbound port 25 reached %s", host)}
		}
		lastErr = err
	}
	return Check{
		Name:   CheckPort25Egress,
		Status: StatusFail,
		Detail: fmt.Sprintf("could not reach any well-known MX host on port 25 (%v) — many cloud providers block outbound 25 by default; ask your host to open it", lastErr),
	}
}

// checkPTR verifies the reverse lookup of MD_PUBLIC_IP returns MD_HELO_NAME,
// forward-confirmed by MD_HELO_NAME's own A record pointing back at the IP.
// PTR is set at the hosting provider, not the DNS zone.
func checkPTR(ctx context.Context, publicIP, heloName string) Check {
	if publicIP == "" || heloName == "" {
		return Check{Name: CheckPTR, Status: StatusFail, Detail: "MD_PUBLIC_IP and MD_HELO_NAME must both be set to verify PTR"}
	}
	names, err := resolver.LookupAddr(ctx, publicIP)
	if err != nil || len(names) == 0 {
		return Check{
			Name:   CheckPTR,
			Status: StatusFail,
			Detail: fmt.Sprintf("no PTR record for %s — PTR is set at the hosting provider, not the DNS zone; ask them to point it at %s", publicIP, heloName),
		}
	}
	matched := false
	for _, n := range names {
		if strings.EqualFold(trimDot(n), trimDot(heloName)) {
			matched = true
			break
		}
	}
	if !matched {
		return Check{
			Name:   CheckPTR,
			Status: StatusFail,
			Detail: fmt.Sprintf("PTR for %s resolves to %s, not %s — ask your hosting provider to update it", publicIP, strings.Join(names, ", "), heloName),
		}
	}
	addrs, err := resolver.LookupHost(ctx, heloName)
	if err != nil || !containsIP(addrs, publicIP) {
		return Check{
			Name:   CheckPTR,
			Status: StatusFail,
			Detail: fmt.Sprintf("PTR for %s matches %s, but %s has no A record pointing back at %s (forward-confirm failed)", publicIP, heloName, heloName, publicIP),
		}
	}
	return Check{Name: CheckPTR, Status: StatusOK, Detail: fmt.Sprintf("%s -> %s, forward-confirmed", publicIP, heloName)}
}

// checkHELOIdentity verifies MD_HELO_NAME is set and resolves to MD_PUBLIC_IP
// — the EHLO/HELO identity every direct domain's MX points at.
func checkHELOIdentity(ctx context.Context, publicIP, heloName string) Check {
	if heloName == "" {
		return Check{Name: CheckHELOIdentity, Status: StatusFail, Detail: "MD_HELO_NAME is not set — required for direct mode"}
	}
	if publicIP == "" {
		return Check{Name: CheckHELOIdentity, Status: StatusFail, Detail: "MD_PUBLIC_IP is not set — cannot verify " + heloName + " resolves to this server"}
	}
	addrs, err := resolver.LookupHost(ctx, heloName)
	if err != nil {
		return Check{Name: CheckHELOIdentity, Status: StatusFail, Detail: fmt.Sprintf("%s does not resolve: %v", heloName, err)}
	}
	if !containsIP(addrs, publicIP) {
		return Check{Name: CheckHELOIdentity, Status: StatusFail, Detail: fmt.Sprintf("%s resolves to %s, not %s", heloName, strings.Join(addrs, ", "), publicIP)}
	}
	return Check{Name: CheckHELOIdentity, Status: StatusOK, Detail: fmt.Sprintf("%s -> %s", heloName, publicIP)}
}

// checkMXListener verifies MD_MX_ADDR is configured and something answers on
// it (self-connect).
func checkMXListener(ctx context.Context, mxAddr string) Check {
	if mxAddr == "" {
		return Check{Name: CheckMXListener, Status: StatusFail, Detail: "MD_MX_ADDR is not set — direct mode requires an inbound :25 listener (conventionally MD_MX_ADDR=:25)"}
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", selfDialAddr(mxAddr))
	if err != nil {
		return Check{Name: CheckMXListener, Status: StatusFail, Detail: fmt.Sprintf("MD_MX_ADDR=%s configured but not answering: %v", mxAddr, err)}
	}
	conn.Close()
	return Check{Name: CheckMXListener, Status: StatusOK, Detail: fmt.Sprintf("listener answering on %s", mxAddr)}
}

// selfDialAddr rewrites a bind address such as ":25" or "0.0.0.0:25" into a
// dialable loopback address for the self-connect probe.
func selfDialAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// checkBlacklist queries MD_PUBLIC_IP against a short DNSBL list. Warn-only
// and never blocks the switch; a fully-unreachable sweep degrades to
// "unavailable" rather than failing (public mirrors rate-limit).
func checkBlacklist(ctx context.Context, publicIP string) Check {
	if publicIP == "" {
		return Check{Name: CheckBlacklist, Status: StatusOK, Detail: "MD_PUBLIC_IP not set — skipped"}
	}
	reversed, err := reverseIPv4(publicIP)
	if err != nil {
		return Check{Name: CheckBlacklist, Status: StatusOK, Detail: "not an IPv4 address — the DNSBL zones queried here are IPv4-only, skipped"}
	}

	var listed []string
	unavailable := 0
	for _, zone := range blacklistZones {
		qctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, lookupErr := resolver.LookupHost(qctx, reversed+"."+zone)
		cancel()
		if lookupErr == nil {
			listed = append(listed, zone)
			continue
		}
		var dnsErr *net.DNSError
		if errors.As(lookupErr, &dnsErr) && dnsErr.IsNotFound {
			continue // not listed on this zone
		}
		unavailable++
	}

	switch {
	case len(listed) > 0:
		return Check{Name: CheckBlacklist, Status: StatusWarn, Detail: fmt.Sprintf("%s is listed on: %s — courtesy check only, never blocks the switch", publicIP, strings.Join(listed, ", "))}
	case unavailable == len(blacklistZones):
		return Check{Name: CheckBlacklist, Status: StatusWarn, Detail: "unavailable — public DNSBL mirrors rate-limit; this is a courtesy check, not monitoring"}
	default:
		return Check{Name: CheckBlacklist, Status: StatusOK, Detail: fmt.Sprintf("%s not listed on %d checked DNSBLs", publicIP, len(blacklistZones))}
	}
}

func reverseIPv4(ip string) (string, error) {
	parsed := net.ParseIP(ip).To4()
	if parsed == nil {
		return "", fmt.Errorf("not an IPv4 address: %s", ip)
	}
	return fmt.Sprintf("%d.%d.%d.%d", parsed[3], parsed[2], parsed[1], parsed[0]), nil
}

func containsIP(addrs []string, ip string) bool {
	for _, a := range addrs {
		if a == ip {
			return true
		}
	}
	return false
}

func trimDot(s string) string {
	return strings.TrimSuffix(strings.TrimSpace(s), ".")
}
