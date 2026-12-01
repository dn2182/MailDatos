package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

type DeliveryRepository interface {
	AutoreplyCheckAndMark(ctx context.Context, mailboxID uuid.UUID, sender string) (subject, body string, ok bool, err error)
	DomainGet(ctx context.Context, id uuid.UUID) (*model.DomainGetRow, error)
	DomainLookupByName(ctx context.Context, name string) (*model.DomainLookup, error)
	FolderList(ctx context.Context, mailboxID uuid.UUID) ([]model.FolderRow, error)
	MessageInsert(ctx context.Context, p model.MessageInsertParams) (uid int64, wasDedup bool, err error)
	OutboundEnqueue(ctx context.Context, mailboxID uuid.UUID, fromAddr string, toAddrs []string, subject string, raw []byte) (uuid.UUID, error)
	ResolveRecipient(ctx context.Context, localPart, domain string) ([]model.ResolveTarget, error)
}

type QueueRepository interface {
	DeliveryRepository
	OutboundClaimBatch(ctx context.Context, limit int) ([]model.ClaimedMessage, error)
	OutboundDefer(ctx context.Context, id uuid.UUID, errMsg string, nextAttemptAt time.Time) error
	OutboundMarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error
	OutboundMarkSent(ctx context.Context, id uuid.UUID, resendEmailID *string, transport string) error
	OutboundRcptList(ctx context.Context, outboundID uuid.UUID, domainID *uuid.UUID) ([]model.OutboundRcptRow, error)
	OutboundRcptSeed(ctx context.Context, outboundID uuid.UUID, rcpts []string) error
	OutboundRcptUpdate(ctx context.Context, outboundID uuid.UUID, rcpt, status string, code *int, errMsg string) error
	OutboundSetRecipients(ctx context.Context, id uuid.UUID, toAddrs []string) error
	OutboundSplitBlind(ctx context.Context, id uuid.UUID) error
}

type SigningRepository interface {
	DKIMKeyGetActive(ctx context.Context, domainID uuid.UUID) (*model.DKIMKey, error)
	DomainLookupByName(ctx context.Context, name string) (*model.DomainLookup, error)
}

type DNSRepository interface {
	DKIMKeyGetActive(ctx context.Context, domainID uuid.UUID) (*model.DKIMKey, error)
	DomainGet(ctx context.Context, id uuid.UUID) (*model.DomainGetRow, error)
	DomainList(ctx context.Context) ([]model.DomainRow, error)
	DomainSetDNSResult(ctx context.Context, id uuid.UUID, ok bool, results json.RawMessage) error
	DomainSetResend(ctx context.Context, id uuid.UUID, resendDomainID string) error
	DomainSetStatus(ctx context.Context, id uuid.UUID, outbound, inbound *string) error
}

type SubmissionRepository interface {
	DeliveryRepository
	AccountCanSendAs(ctx context.Context, accountID uuid.UUID, localPart, domain string) (bool, error)

	OutboundSubmit(ctx context.Context, mailboxID uuid.UUID, fromAddr string, toAddrs []string, subject string, raw []byte, messageID string) error
}

type MailboxRepository interface {
	FolderCreate(ctx context.Context, mailboxID uuid.UUID, name string) (uuid.UUID, error)
	FolderExpunge(ctx context.Context, folderID uuid.UUID) ([]int64, error)
	FolderList(ctx context.Context, mailboxID uuid.UUID) ([]model.FolderRow, error)
	MessageGetRaw(ctx context.Context, folderID uuid.UUID, uid int64) ([]byte, error)
	MessageAppend(ctx context.Context, p model.MessageInsertParams, answered, flagged, deleted bool, keywords []string) (int64, error)
	MessageList(ctx context.Context, folderID uuid.UUID, uidFrom int64, uidTo *int64, limit int) ([]model.MessageRow, error)
	MessageMove(ctx context.Context, srcFolderID uuid.UUID, uid int64, dstFolderID uuid.UUID) (int64, error)
	MessageSearch(ctx context.Context, folderID uuid.UUID, query string, limit int) ([]int64, error)
	MessageSetFlags(ctx context.Context, folderID uuid.UUID, uid int64,
		seen, answered, flagged, deleted, draft *bool, keywords []string) error
}

type MailboxLoginRepository interface {
	AccountGetAuth(ctx context.Context, localPart, domain string) (*model.AccountAuth, error)
	AccountTouchLogin(ctx context.Context, id uuid.UUID) error
	AuthRecord(ctx context.Context, ip, protocol, username string, success bool) (*time.Time, error)
}
