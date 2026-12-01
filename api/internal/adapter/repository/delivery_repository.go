package repository

import (
	"context"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// ResolveRecipient expands an inbound address (local part + domain) into its
// delivery targets: domain-alias translation, direct mailboxes (with forward_to
// expansion), multi-target aliases, and catch-all fallback. Returns no rows when
// the address does not resolve.
func (s *Store) ResolveRecipient(ctx context.Context, localPart, domain string) ([]model.ResolveTarget, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT kind, mailbox_id, external_addr FROM sp_resolve_recipient($1, $2)`,
		localPart, domain)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.ResolveTarget{}
	for rows.Next() {
		var t model.ResolveTarget
		if err := rows.Scan(&t.Kind, &t.MailboxID, &t.ExternalAddr); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, t)
	}
	return out, wrapErr(rows.Err())
}
