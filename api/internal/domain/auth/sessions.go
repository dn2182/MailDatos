package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
)

const SessionCookieName = "md_session"

// Claims is the account identity attached to an authenticated request,
// resolved from an opaque session token by sp_session_validate. IsAdmin
// gates panel admin features; every other authenticated route is open to
// any active account.
// AdminDomainID: nil = super admin (all domains); set = domain admin
// restricted to that one domain.
type Claims struct {
	AccountID     uuid.UUID
	IsAdmin       bool
	AdminDomainID *uuid.UUID
	DisplayName   string
}

// GenerateToken returns a fresh opaque bearer token: 32 random bytes, hex-encoded.
// The raw value is handed to the client once; only its hash is stored.
func GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// HashToken returns the SHA-256 hex of a token — the value persisted as token_hash.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
