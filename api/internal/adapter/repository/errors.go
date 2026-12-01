package repository

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

var procErrors = map[string]error{
	"MD_QUOTA_EXCEEDED":                    domain.ErrQuotaExceeded,
	"MD_SEND_LIMIT_EXCEEDED":               domain.ErrSendLimitExceeded,
	"MD_RECEIVE_LIMIT_EXCEEDED":            domain.ErrRecvLimitExceeded,
	"MD_MESSAGE_TOO_LARGE":                 domain.ErrMessageTooLarge,
	"MD_MAILBOX_NOT_FOUND":                 domain.ErrNotFound,
	"MD_FOLDER_NOT_FOUND":                  domain.ErrNotFound,
	"MD_MESSAGE_NOT_FOUND":                 domain.ErrNotFound,
	"MD_DOMAIN_NOT_FOUND":                  domain.ErrDomainNotFound,
	"MD_GROUP_NOT_FOUND":                   domain.ErrGroupNotFound,
	"MD_ALIAS_CHAIN_NOT_ALLOWED":           domain.ErrAliasChainNotAllowed,
	"MD_DOMAIN_IS_ALIAS":                   domain.ErrDomainIsAlias,
	"MD_ADDRESS_CONFLICT":                  domain.ErrAddressConflict,
	"MD_DOMAIN_HAS_DEPENDENTS":             domain.ErrDomainHasDependents,
	"MD_DOMAIN_HAS_ALIAS_CHILDREN":         domain.ErrDomainHasAliasChildren,
	"MD_NO_DKIM_KEY":                       domain.ErrNoDKIMKey,
	"MD_INVALID_TRANSPORT":                 domain.ErrInvalidTransport,
	"MD_INVALID_OUTBOUND_RECIPIENT_STATUS": domain.ErrInvalidRcptStatus,
	"MD_DOMAIN_NOT_HOSTED":                 domain.ErrDomainNotHosted,
	"MD_LAST_ACTIVE_ADMIN":                 domain.ErrLastActiveAdmin,
	"MD_ADMIN_SCOPE_INVALID":               domain.ErrAdminScopeInvalid,
	"MD_DKIM_KEY_NOT_FOUND":                domain.ErrNotFound,
	"MD_INVALID_DKIM_KEY":                  domain.ErrInvalidDKIMKey,
	"MD_RESEND_KEY_NOT_FOUND":              domain.ErrNotFound,
	"MD_INVALID_RESEND_KEY":                domain.ErrInvalidResendKey,
}

func wrapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return fmt.Errorf("%w: %s", domain.ErrDuplicate, pgErr.ConstraintName)
		}
		// FK NO ACTION on the domain_id/alias_of references is the atomic
		// guarantee behind sp_domain_delete's EXISTS guards; a row inserted
		// inside the race window surfaces here instead of as an MD_* message.
		if pgErr.Code == "23503" {
			return fmt.Errorf("%w: %s", domain.ErrDomainHasDependents, pgErr.ConstraintName)
		}
		for prefix, typed := range procErrors {
			if strings.HasPrefix(pgErr.Message, prefix) {
				return fmt.Errorf("%w: %s", typed, pgErr.Message)
			}
		}
	}
	return err
}
