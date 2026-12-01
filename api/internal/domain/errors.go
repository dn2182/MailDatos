package domain

import "errors"

// Typed errors for the MD_* exceptions raised by stored procedures.
// Protocol layers map these to their own responses (SMTP 552, IMAP
// NO [OVERQUOTA], HTTP 4xx).
var (
	ErrNotFound               = errors.New("not found")
	ErrQuotaExceeded          = errors.New("mailbox storage quota exceeded")
	ErrSendLimitExceeded      = errors.New("daily send limit exceeded")
	ErrRecvLimitExceeded      = errors.New("daily receive limit exceeded")
	ErrMessageTooLarge        = errors.New("message exceeds size limit")
	ErrDuplicate              = errors.New("already exists")
	ErrDomainNotFound         = errors.New("domain not found")
	ErrGroupNotFound          = errors.New("group not found")
	ErrAliasChainNotAllowed   = errors.New("alias domains cannot themselves be aliased")
	ErrDomainIsAlias          = errors.New("domain is an alias domain")
	ErrAddressConflict        = errors.New("address already in use")
	ErrDomainHasDependents    = errors.New("domain still has mailboxes, aliases, or groups")
	ErrDomainHasAliasChildren = errors.New("domain is aliased by other domains")
	ErrNoDKIMKey              = errors.New("domain has no active DKIM key")
	ErrInvalidTransport       = errors.New("invalid transport")
	ErrInvalidRcptStatus      = errors.New("invalid outbound recipient status")
	ErrDomainNotHosted        = errors.New("domain is not hosted")
	ErrLastActiveAdmin        = errors.New("cannot deactivate the last active admin")
	ErrAdminScopeInvalid      = errors.New("invalid admin scope")
	ErrInvalidDKIMKey         = errors.New("invalid DKIM key fields")
	ErrInvalidResendKey       = errors.New("invalid Resend key fields")
)

var ErrForbidden = errors.New("outside your domain-admin scope")
var ErrSelfDelete = Conflict("you cannot delete your own account")

type InvalidInput string

func (e InvalidInput) Error() string { return string(e) }

type Conflict string

func (e Conflict) Error() string { return string(e) }

var ErrCredentials = errors.New("invalid credentials")

type Unavailable string

func (e Unavailable) Error() string { return string(e) }
