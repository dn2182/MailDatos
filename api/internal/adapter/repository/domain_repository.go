package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// DomainCreate creates a domain. aliasOf, when non-nil, makes the new domain
// an alias of an existing real domain: every local part on the target
// answers here too (enforced by sp_domain_create; no alias chains).
func (s *Store) DomainCreate(ctx context.Context, name string, aliasOf *uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, "SELECT sp_domain_create($1, $2)", name, aliasOf).Scan(&id)
	return id, wrapErr(err)
}

func (s *Store) DomainDeactivate(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_domain_deactivate($1)", id)
	return wrapErr(err)
}

func (s *Store) DomainDelete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_domain_delete($1)", id)
	return wrapErr(err)
}

func (s *Store) DomainGet(ctx context.Context, id uuid.UUID) (*model.DomainGetRow, error) {
	var d model.DomainGetRow
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, alias_of, alias_of_name, transport, resend_domain_id, outbound_status, inbound_status,
		        dns_ok, dns_last_checked_at, dns_results, is_active, created_at, updated_at
		 FROM sp_domain_get($1)`, id).Scan(
		&d.ID, &d.Name, &d.AliasOf, &d.AliasOfName, &d.Transport, &d.ResendDomainID, &d.OutboundStatus, &d.InboundStatus,
		&d.DNSOk, &d.DNSLastCheckedAt, &d.DNSResults, &d.IsActive, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &d, nil
}

func (s *Store) DomainList(ctx context.Context) ([]model.DomainRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, alias_of, alias_of_name, transport, resend_domain_id, outbound_status, inbound_status,
		        dns_ok, dns_last_checked_at, is_active, mailbox_count, created_at
		 FROM sp_domain_list()`)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.DomainRow{}
	for rows.Next() {
		var d model.DomainRow
		if err := rows.Scan(&d.ID, &d.Name, &d.AliasOf, &d.AliasOfName, &d.Transport, &d.ResendDomainID, &d.OutboundStatus,
			&d.InboundStatus, &d.DNSOk, &d.DNSLastCheckedAt, &d.IsActive,
			&d.MailboxCount, &d.CreatedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, d)
	}
	return out, wrapErr(rows.Err())
}

// DomainLookupByName resolves a domain by its name, as used at outbound-send
// time to pick a transport for the From-domain.
func (s *Store) DomainLookupByName(ctx context.Context, name string) (*model.DomainLookup, error) {
	var d model.DomainLookup
	err := s.pool.QueryRow(ctx,
		`SELECT id, alias_of, is_active, inbound_status
		 FROM sp_domain_lookup_by_name($1)`, name).Scan(
		&d.ID, &d.AliasOf, &d.IsActive, &d.InboundStatus)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &d, nil
}

func (s *Store) DomainSetDNSResult(ctx context.Context, id uuid.UUID, ok bool, results json.RawMessage) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_domain_set_dns_result($1, $2, $3)", id, ok, results)
	return wrapErr(err)
}

func (s *Store) DomainSetResend(ctx context.Context, id uuid.UUID, resendDomainID string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_domain_set_resend($1, $2)", id, resendDomainID)
	return wrapErr(err)
}

// DomainSetStatus updates outbound/inbound status; a nil pointer leaves that
// status unchanged (the proc COALESCEs NULL to the current value).
func (s *Store) DomainSetStatus(ctx context.Context, id uuid.UUID, outbound, inbound *string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_domain_set_status($1, $2, $3)", id, outbound, inbound)
	return wrapErr(err)
}

// DomainSetTransport flips a domain's outbound transport. Switching to
// 'direct' is rejected (MD_NO_DKIM_KEY) when the domain has no active DKIM
// key.
func (s *Store) DomainSetTransport(ctx context.Context, id uuid.UUID, transport string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_domain_set_transport($1, $2)", id, transport)
	return wrapErr(err)
}

// DomainUpdateSettings applies the settings-only domain edit. setAlias false
// leaves alias_of untouched; true with aliasOf nil un-aliases the domain.
// isActive nil leaves the active flag unchanged.
func (s *Store) DomainUpdateSettings(ctx context.Context, id uuid.UUID, setAlias bool, aliasOf *uuid.UUID, isActive *bool) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_domain_update_settings($1, $2, $3, $4)",
		id, setAlias, aliasOf, isActive)
	return wrapErr(err)
}
