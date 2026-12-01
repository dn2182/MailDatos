package repository

import (
	"context"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

func (s *Store) GroupCreate(ctx context.Context, domainID uuid.UUID, localPart, displayName string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_group_create($1, $2, $3)", domainID, localPart, displayName).Scan(&id)
	return id, wrapErr(err)
}

func (s *Store) GroupDelete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_group_delete($1)", id)
	return wrapErr(err)
}

func (s *Store) GroupGet(ctx context.Context, id uuid.UUID) (*model.GroupDetailRow, error) {
	var g model.GroupDetailRow
	err := s.pool.QueryRow(ctx,
		`SELECT id, domain_id, domain_name, local_part, display_name, is_active, created_at, updated_at, members
		 FROM sp_group_get($1)`, id).Scan(
		&g.ID, &g.DomainID, &g.DomainName, &g.LocalPart, &g.DisplayName,
		&g.IsActive, &g.CreatedAt, &g.UpdatedAt, &g.Members)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &g, nil
}

func (s *Store) GroupList(ctx context.Context, domainID *uuid.UUID) ([]model.GroupRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, domain_id, domain_name, local_part, display_name, is_active, member_count, created_at
		 FROM sp_group_list($1)`, domainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.GroupRow{}
	for rows.Next() {
		var g model.GroupRow
		if err := rows.Scan(&g.ID, &g.DomainID, &g.DomainName, &g.LocalPart, &g.DisplayName,
			&g.IsActive, &g.MemberCount, &g.CreatedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, g)
	}
	return out, wrapErr(rows.Err())
}

// GroupMemberAdd adds a mailbox to a group; idempotent (re-adding an
// existing member is a no-op).
func (s *Store) GroupMemberAdd(ctx context.Context, groupID, mailboxID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_group_member_add($1, $2)", groupID, mailboxID)
	return wrapErr(err)
}

func (s *Store) GroupMemberRemove(ctx context.Context, groupID, mailboxID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_group_member_remove($1, $2)", groupID, mailboxID)
	return wrapErr(err)
}

func (s *Store) GroupUpdate(ctx context.Context, id uuid.UUID, displayName *string, isActive *bool) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_group_update($1, $2, $3)", id, displayName, isActive)
	return wrapErr(err)
}
