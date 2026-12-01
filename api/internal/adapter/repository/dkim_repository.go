package repository

import (
	"context"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// DKIMKeyCreate stores a new DKIM signing key for a domain, deactivating any
// prior active key in the same transaction (rotation is one call). Returns
// the new key's id.
func (s *Store) DKIMKeyCreate(ctx context.Context, domainID uuid.UUID, selector, algorithm, privateKey, publicTXT string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_dkim_key_create($1, $2, $3, $4, $5)",
		domainID, selector, algorithm, privateKey, publicTXT).Scan(&id)
	return id, wrapErr(err)
}

// DKIMKeyGetActive returns the domain's active signing key, or model.ErrNotFound if
// none exists.
func (s *Store) DKIMKeyGetActive(ctx context.Context, domainID uuid.UUID) (*model.DKIMKey, error) {
	var k model.DKIMKey
	err := s.pool.QueryRow(ctx,
		`SELECT id, domain_id, selector, algorithm, private_key, public_txt, created_at
		 FROM sp_dkim_key_get_active($1)`, domainID).Scan(
		&k.ID, &k.DomainID, &k.Selector, &k.Algorithm, &k.PrivateKey, &k.PublicTXT, &k.CreatedAt)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &k, nil
}

// DKIMKeyList lists signing keys. domainID nil lists every domain's keys
// (the flat /api/dkim-keys resource); a non-nil pointer scopes to one domain.
func (s *Store) DKIMKeyList(ctx context.Context, domainID *uuid.UUID) ([]model.DKIMKeyListRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, domain_id, selector, algorithm, public_txt, is_active, status, created_at, rotated_at
		 FROM sp_dkim_key_list($1)`, domainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.DKIMKeyListRow{}
	for rows.Next() {
		var k model.DKIMKeyListRow
		if err := rows.Scan(&k.ID, &k.DomainID, &k.Selector, &k.Algorithm,
			&k.PublicTXT, &k.IsActive, &k.Status, &k.CreatedAt, &k.RotatedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, k)
	}
	return out, wrapErr(rows.Err())
}

// DKIMKeyGet returns a single key by id (no private material — same shape as
// DKIMKeyList's rows). model.ErrNotFound (mapped from MD_DKIM_KEY_NOT_FOUND) when
// the id does not exist.
func (s *Store) DKIMKeyGet(ctx context.Context, id uuid.UUID) (*model.DKIMKeyListRow, error) {
	var k model.DKIMKeyListRow
	err := s.pool.QueryRow(ctx,
		`SELECT id, domain_id, selector, algorithm, public_txt, is_active, status, created_at, rotated_at
		 FROM sp_dkim_key_get($1)`, id).Scan(
		&k.ID, &k.DomainID, &k.Selector, &k.Algorithm, &k.PublicTXT, &k.IsActive, &k.Status, &k.CreatedAt, &k.RotatedAt)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &k, nil
}

// DKIMKeyUpdate replaces a key's fields in place, private material included.
// Not used by the panel's edit endpoint (sp_dkim_key_get/list never return
// the private key, so the panel has nothing to resend) — kept for a future
// "import an externally-generated key" flow. Panel status edits go through
// DKIMKeySetStatus instead.
func (s *Store) DKIMKeyUpdate(ctx context.Context, id uuid.UUID, selector, algorithm, privateKey, publicTXT, status string) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_dkim_key_update($1, $2, $3, $4, $5, $6)",
		id, selector, algorithm, privateKey, publicTXT, status)
	return wrapErr(err)
}

// DKIMKeySetStatus is the panel's PUT /dkim-keys/{id}: a status-only change
// (activate/deactivate/revoke) that never touches key material.
func (s *Store) DKIMKeySetStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_dkim_key_set_status($1, $2)", id, status)
	return wrapErr(err)
}

func (s *Store) DKIMKeyDelete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_dkim_key_delete($1)", id)
	return wrapErr(err)
}

// DKIMKeyRotate creates a fresh active key for domainID/selector, deactivating
// the prior active key on that selector. Returns the new key's id.
func (s *Store) DKIMKeyRotate(ctx context.Context, domainID uuid.UUID, selector, algorithm, privateKey, publicTXT string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_dkim_key_rotate($1, $2, $3, $4, $5)",
		domainID, selector, algorithm, privateKey, publicTXT).Scan(&id)
	return id, wrapErr(err)
}
