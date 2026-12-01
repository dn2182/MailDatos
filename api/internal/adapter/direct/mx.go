package direct

import (
	"context"
	"fmt"
	"net"
	"strings"
)

// resolveTargets returns delivery targets for domain in preference order, as
// "host:25" pairs. override, when non-empty, short-circuits resolution
// entirely in local tests. With no MX records, it falls back to the
// domain's own address per RFC 5321 §5.1.
func resolveTargets(ctx context.Context, domain, override string) ([]string, error) {
	if override != "" {
		return []string{override}, nil
	}

	mxRecords, mxErr := net.DefaultResolver.LookupMX(ctx, domain)
	if mxErr == nil && len(mxRecords) > 0 {
		targets := make([]string, 0, len(mxRecords))
		for _, mx := range mxRecords {
			host := strings.TrimSuffix(mx.Host, ".")
			if host == "" {
				continue
			}
			targets = append(targets, net.JoinHostPort(host, "25"))
		}
		if len(targets) > 0 {
			return targets, nil
		}
	}

	// No usable MX — RFC 5321 §5.1 falls back to the domain's own address
	// record. LookupHost also succeeding confirms the domain resolves at
	// all, which is what makes this a legitimate fallback rather than
	// papering over a typo'd recipient domain.
	if _, err := net.DefaultResolver.LookupHost(ctx, domain); err != nil {
		if mxErr != nil {
			return nil, fmt.Errorf("mx lookup: %w", mxErr)
		}
		return nil, fmt.Errorf("no mx records and address lookup failed: %w", err)
	}
	return []string{net.JoinHostPort(domain, "25")}, nil
}
