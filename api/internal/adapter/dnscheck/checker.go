package dnscheck

import (
	"context"
	"net"
	"strings"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

var resolver = &net.Resolver{}

func ResolveRecord(ctx context.Context, record, recType, name, expected string) domain.DNSCheck {
	c := domain.DNSCheck{Record: record, Type: strings.ToUpper(recType), Name: name, Expected: expected}
	switch c.Type {
	case "TXT":
		txts, err := resolver.LookupTXT(ctx, name)
		c.Found = strings.Join(txts, " ")
		c.Ok = err == nil && expected != "" && strings.Contains(c.Found, expected)
	case "MX":
		mxs, err := resolver.LookupMX(ctx, name)
		var hosts []string
		want := trimDot(expected)
		for _, mx := range mxs {
			host := trimDot(mx.Host)
			hosts = append(hosts, host)
			if strings.EqualFold(host, want) {
				c.Ok = true
			}
		}
		c.Found = strings.Join(hosts, " ")
		if err != nil {
			c.Ok = false
		}
	case "A", "AAAA":
		addrs, err := resolver.LookupHost(ctx, name)
		c.Found = strings.Join(addrs, " ")
		for _, a := range addrs {
			if a == expected {
				c.Ok = true
			}
		}
		if err != nil {
			c.Ok = false
		}
	case "CNAME":
		cname, err := resolver.LookupCNAME(ctx, name)
		c.Found = trimDot(cname)
		c.Ok = err == nil && strings.EqualFold(c.Found, trimDot(expected))
	default:
		txts, err := resolver.LookupTXT(ctx, name)
		c.Found = strings.Join(txts, " ")
		c.Ok = err == nil && expected != "" && strings.Contains(c.Found, expected)
	}
	return c
}

func trimDot(s string) string {
	return strings.TrimSuffix(strings.TrimSpace(s), ".")
}
