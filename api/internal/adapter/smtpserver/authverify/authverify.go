// Package authverify evaluates SPF, DKIM, and DMARC for one inbound message
// and formats the verdicts as a standard Authentication-Results header. Enforcement is stamp-only in v1: every result feeds the
// header, none of them can block delivery. The verdict remains visible to mail
// clients and to a future classifier without risking message loss. Every
// DNS-bound lookup accepts an injectable resolver so callers can
// exercise the evaluators against fixture DNS instead of the live internet.
package authverify

import (
	"bytes"
	"context"
	"net"
	"strings"

	"blitiri.com.ar/go/spf"
	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
	"github.com/emersion/go-msgauth/authres"
	"github.com/emersion/go-msgauth/dkim"
	"github.com/emersion/go-msgauth/dmarc"
)

// Params carries everything needed to evaluate one inbound message.
type Params struct {
	// Identity is this server's own identity (MD_HELO_NAME, falling back to
	// the OS hostname) — used as the Authentication-Results authserv-id.
	Identity string
	// RemoteIP is the connecting client's address. Nil degrades the SPF
	// result to "none" rather than failing evaluation outright.
	RemoteIP net.IP
	// ClientHelo is the EHLO/HELO domain the connecting client announced —
	// SPF's fallback identity when EnvelopeFrom has no domain part.
	ClientHelo string
	// EnvelopeFrom is the MAIL FROM address; empty for a null-sender bounce.
	EnvelopeFrom string
	// Raw is the full message as received, unsigned by us.
	Raw []byte

	// Resolver overrides for tests (fixture DNS instead of the internet). A
	// nil field uses the real resolver, bound to ctx.
	SPFResolver    spf.DNSResolver
	DKIMLookupTXT  func(domain string) ([]string, error)
	DMARCLookupTXT func(domain string) ([]string, error)
}

// Header evaluates SPF, DKIM, and DMARC and returns the formatted
// Authentication-Results header value (everything after the field name).
func Header(ctx context.Context, p Params) string {
	spfResult := checkSPF(ctx, p)
	dkimResults := checkDKIM(ctx, p)
	dmarcResult := checkDMARC(ctx, p, spfResult, dkimResults)

	results := make([]authres.Result, 0, 2+len(dkimResults))
	results = append(results, spfResult)
	results = append(results, dkimResults...)
	results = append(results, dmarcResult)
	return authres.Format(p.Identity, results)
}

func checkSPF(ctx context.Context, p Params) *authres.SPFResult {
	if p.RemoteIP == nil {
		return &authres.SPFResult{Value: authres.ResultNone, From: p.EnvelopeFrom, Helo: p.ClientHelo}
	}

	opts := []spf.Option{spf.WithContext(ctx)}
	if p.SPFResolver != nil {
		opts = append(opts, spf.WithResolver(p.SPFResolver))
	}
	result, err := spf.CheckHostWithSender(p.RemoteIP, p.ClientHelo, p.EnvelopeFrom, opts...)
	reason := ""
	if err != nil {
		reason = err.Error()
	}
	return &authres.SPFResult{
		Value:  authres.ResultValue(result),
		Reason: reason,
		From:   p.EnvelopeFrom,
		Helo:   p.ClientHelo,
	}
}

func checkDKIM(ctx context.Context, p Params) []authres.Result {
	opts := &dkim.VerifyOptions{}
	if p.DKIMLookupTXT != nil {
		opts.LookupTXT = p.DKIMLookupTXT
	} else {
		opts.LookupTXT = func(domain string) ([]string, error) {
			return net.DefaultResolver.LookupTXT(ctx, domain)
		}
	}

	verifications, err := dkim.VerifyWithOptions(bytes.NewReader(p.Raw), opts)
	if len(verifications) == 0 {
		reason := ""
		if err != nil {
			reason = err.Error()
		}
		return []authres.Result{&authres.DKIMResult{Value: authres.ResultNone, Reason: reason}}
	}

	out := make([]authres.Result, 0, len(verifications))
	for _, v := range verifications {
		var value authres.ResultValue = authres.ResultPass
		reason := ""
		if v.Err != nil {
			reason = v.Err.Error()
			switch {
			case dkim.IsPermFail(v.Err):
				value = authres.ResultPermError
			case dkim.IsTempFail(v.Err):
				value = authres.ResultTempError
			default:
				value = authres.ResultFail
			}
		}
		out = append(out, &authres.DKIMResult{Value: value, Reason: reason, Domain: v.Domain, Identifier: v.Identifier})
	}
	return out
}

// checkDMARC fetches the header-From domain's DMARC policy and evaluates
// alignment against the SPF and DKIM results already computed. It never
// itself vetoes delivery — the caller only stamps the verdict.
func checkDMARC(ctx context.Context, p Params, spfResult *authres.SPFResult, dkimResults []authres.Result) *authres.DMARCResult {
	fromDomain := headerFromDomain(p.Raw)
	if fromDomain == "" {
		return &authres.DMARCResult{Value: authres.ResultNone}
	}

	opts := &dmarc.LookupOptions{}
	if p.DMARCLookupTXT != nil {
		opts.LookupTXT = p.DMARCLookupTXT
	} else {
		opts.LookupTXT = func(domain string) ([]string, error) {
			return net.DefaultResolver.LookupTXT(ctx, domain)
		}
	}

	record, err := dmarc.LookupWithOptions(fromDomain, opts)
	if err != nil {
		if dmarc.IsTempFail(err) {
			return &authres.DMARCResult{Value: authres.ResultTempError, From: fromDomain}
		}
		// No policy published (or unparseable) — DMARC has nothing to
		// enforce for this domain; that is a normal, common case, not a
		// failure worth logging.
		return &authres.DMARCResult{Value: authres.ResultNone, From: fromDomain}
	}

	spfAligned := spfResult.Value == authres.ResultPass &&
		aligned(record.SPFAlignment, fromDomain, domainOf(p.EnvelopeFrom))

	dkimAligned := false
	for _, r := range dkimResults {
		dr, ok := r.(*authres.DKIMResult)
		if ok && dr.Value == authres.ResultPass && aligned(record.DKIMAlignment, fromDomain, dr.Domain) {
			dkimAligned = true
			break
		}
	}

	if spfAligned || dkimAligned {
		return &authres.DMARCResult{Value: authres.ResultPass, From: fromDomain}
	}
	return &authres.DMARCResult{Value: authres.ResultFail, From: fromDomain}
}

// aligned reports whether two domains satisfy a DMARC alignment mode.
// Relaxed alignment is approximated as an organizational-domain match via
// label-suffix comparison — there is no public-suffix-list lookup here, so
// a handful of edge cases (e.g. multi-label public suffixes like co.uk)
// resolve more permissively than a full PSL-aware implementation would.
// Acceptable for stamp-only v1: the verdict never blocks delivery, and a
// false "aligned" only ever nudges a downstream spam score, never a rejection.
func aligned(mode dmarc.AlignmentMode, a, b string) bool {
	if b == "" {
		return false
	}
	a = strings.ToLower(strings.TrimSuffix(a, "."))
	b = strings.ToLower(strings.TrimSuffix(b, "."))
	if a == b {
		return true
	}
	if mode == dmarc.AlignmentStrict {
		return false
	}
	return strings.HasSuffix(a, "."+b) || strings.HasSuffix(b, "."+a)
}

// headerFromDomain extracts the domain part of the message's header From —
// the identifier DMARC aligns against, distinct from the envelope sender.
func headerFromDomain(raw []byte) string {
	mr, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil && !message.IsUnknownCharset(err) {
		return ""
	}
	list, err := mr.Header.AddressList("From")
	if err != nil || len(list) == 0 {
		return ""
	}
	return domainOf(list[0].Address)
}

func domainOf(addr string) string {
	i := strings.LastIndexByte(addr, '@')
	if i < 0 || i == len(addr)-1 {
		return ""
	}
	return addr[i+1:]
}
