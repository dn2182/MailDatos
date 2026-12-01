package repository

import (
	"context"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

func scanResendAPIKeyRow(row interface {
	Scan(dest ...any) error
}) (*model.ResendAPIKeyRow, error) {
	var k model.ResendAPIKeyRow
	err := row.Scan(&k.ID, &k.Label, &k.DomainID, &k.Status, &k.CreatedAt, &k.UpdatedAt, &k.RevokedAt)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &k, nil
}

func (s *Store) ResendKeyCreate(ctx context.Context, label, keyValue string, domainID *uuid.UUID, status string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_resend_key_create($1, $2, $3, $4)", label, keyValue, domainID, status).Scan(&id)
	return id, wrapErr(err)
}

// ResendKeyList lists managed keys. domainID nil lists every domain's keys
// plus the default row (super-admin view); a non-nil pointer scopes to one
// domain (domain-admin view — never includes the default row).
func (s *Store) ResendKeyList(ctx context.Context, domainID *uuid.UUID) ([]model.ResendAPIKeyRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, label, domain_id, status, created_at, updated_at, revoked_at
		 FROM sp_resend_key_list($1)`, domainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.ResendAPIKeyRow{}
	for rows.Next() {
		k, err := scanResendAPIKeyRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *k)
	}
	return out, wrapErr(rows.Err())
}

// ResendKeyResolve resolves the active Resend key for fromDomain via
// sp_resend_key_resolve: the domain's own active key, falling back to the
// active instance-wide default. fromDomain "" matches only the default row
// (no domain name equals the empty string). Returns model.ErrNotFound when neither
// exists — callers treat that as "not configured", not an error to surface.
func (s *Store) ResendKeyResolve(ctx context.Context, fromDomain string) (*model.ResendKeyResolved, error) {
	var k model.ResendKeyResolved
	err := s.pool.QueryRow(ctx,
		"SELECT id, key_value, domain_id FROM sp_resend_key_resolve($1)", fromDomain).
		Scan(&k.ID, &k.KeyValue, &k.DomainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &k, nil
}

func (s *Store) ResendKeyGet(ctx context.Context, id uuid.UUID) (*model.ResendAPIKeyRow, error) {
	return scanResendAPIKeyRow(s.pool.QueryRow(ctx,
		`SELECT id, label, domain_id, status, created_at, updated_at, revoked_at
		 FROM sp_resend_key_get($1)`, id))
}

// ResendKeyUpdate edits a key in place. keyValue nil leaves the stored secret
// unchanged — the panel never has it to resend (sp_resend_key_get/list
// withhold key_value), so a label/domain/status-only edit must omit it.
func (s *Store) ResendKeyUpdate(ctx context.Context, id uuid.UUID, label string, keyValue *string, domainID *uuid.UUID, status string) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_resend_key_update($1, $2, $3, $4, $5)", id, label, keyValue, domainID, status)
	return wrapErr(err)
}

func (s *Store) ResendKeyDelete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_resend_key_delete($1)", id)
	return wrapErr(err)
}

// ResendKeyRotate demotes id's row to disabled and inserts a fresh active row
// in the same slot (same label/domain) with newKeyValue, returning the new
// row's id.
func (s *Store) ResendKeyRotate(ctx context.Context, id uuid.UUID, newKeyValue string) (uuid.UUID, error) {
	var newID uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_resend_key_rotate($1, $2)", id, newKeyValue).Scan(&newID)
	return newID, wrapErr(err)
}
