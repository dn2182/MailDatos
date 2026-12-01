package repository

import (
	"context"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// AliasCreate inserts an alias with exactly one target: a local mailbox
// (targetMailboxID non-nil) or an external address (targetExternal non-nil).
func (s *Store) AliasCreate(ctx context.Context, domainID uuid.UUID, localPart string, targetMailboxID *uuid.UUID, targetExternal *string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_alias_create($1, $2, $3, $4)",
		domainID, localPart, targetMailboxID, targetExternal).Scan(&id)
	return id, wrapErr(err)
}

// domainID guards domain-admin calls: when set, an alias outside that domain
// is reported as not found instead of deleted.
func (s *Store) AliasDelete(ctx context.Context, id uuid.UUID, domainID *uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_alias_delete($1, $2)", id, domainID)
	return wrapErr(err)
}

func (s *Store) AliasList(ctx context.Context, domainID, mailboxID *uuid.UUID) ([]model.AliasRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, domain_id, domain_name, local_part, target_mailbox_id,
		        target_mailbox, target_external, is_active
		 FROM sp_alias_list($1, $2)`, domainID, mailboxID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.AliasRow{}
	for rows.Next() {
		var a model.AliasRow
		if err := rows.Scan(&a.ID, &a.DomainID, &a.DomainName, &a.LocalPart,
			&a.TargetMailboxID, &a.TargetMailbox, &a.TargetExternal, &a.IsActive); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, a)
	}
	return out, wrapErr(rows.Err())
}
