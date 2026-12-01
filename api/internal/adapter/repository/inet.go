package repository

import (
	"fmt"
	"net/netip"
)

// parseInet converts a plain IP string into a netip.Addr for binding to a
// Postgres inet parameter (pgx registers netip.Addr as an inet variant).
func parseInet(ip string) (netip.Addr, error) {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("invalid ip %q: %w", ip, err)
	}
	return addr, nil
}
