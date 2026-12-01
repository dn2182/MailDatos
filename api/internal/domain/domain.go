package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DKIMKeyListRow is a domain's signing key without the private material —
// sp_dkim_key_list never returns it.
type DKIMKeyListRow struct {
	ID        uuid.UUID
	DomainID  uuid.UUID
	Selector  string
	Algorithm string
	PublicTXT string
	IsActive  bool
	Status    string
	CreatedAt time.Time
	RotatedAt *time.Time
}

// ResendAPIKeyRow is a managed Resend API key. The raw key_value is
// write-only: sp_resend_key_list/get never select it (only
// sp_resend_key_resolve does, via ResendKeyResolve, for the runtime sender —
// see resendsender). This matches www/src/api/resendKeys.ts.
type ResendAPIKeyRow struct {
	ID        uuid.UUID
	Label     string
	DomainID  *uuid.UUID
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	RevokedAt *time.Time
}

// ResendKeyResolved is the runtime-only shape returned by ResendKeyResolve —
// the sole store method that selects key_value. Never serialize this to JSON.
type ResendKeyResolved struct {
	ID       uuid.UUID
	KeyValue string
	DomainID *uuid.UUID
}

// DKIMKey is a domain's signing key. Fetched via DKIMKeyGetActive, this is
// the only wrapper that carries PrivateKey — the direct-transport signer is
// meant to be its sole consumer.
type DKIMKey struct {
	ID         uuid.UUID
	DomainID   uuid.UUID
	Selector   string
	Algorithm  string
	PrivateKey string
	PublicTXT  string
	CreatedAt  time.Time
}

// DomainLookup is the minimal row returned by name-based domain resolution.
type DomainLookup struct {
	ID            uuid.UUID
	AliasOf       *uuid.UUID
	IsActive      bool
	InboundStatus string
}

type DomainRow struct {
	ID               uuid.UUID
	Name             string
	AliasOf          *uuid.UUID
	AliasOfName      *string
	Transport        string
	ResendDomainID   *string
	OutboundStatus   string
	InboundStatus    string
	DNSOk            bool
	DNSLastCheckedAt *time.Time
	IsActive         bool
	MailboxCount     int64
	CreatedAt        time.Time
}

type DomainGetRow struct {
	ID               uuid.UUID
	Name             string
	AliasOf          *uuid.UUID
	AliasOfName      *string
	Transport        string
	ResendDomainID   *string
	OutboundStatus   string
	InboundStatus    string
	DNSOk            bool
	DNSLastCheckedAt *time.Time
	DNSResults       json.RawMessage
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
