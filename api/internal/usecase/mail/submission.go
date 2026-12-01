package mail

import (
	"context"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/usecase"
	"github.com/dn2182/MailDatos/api/internal/usecase/delivery"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

type SubmissionService struct {
	repo    usecase.SubmissionRepository
	senders transport.Senders
}

func NewSubmission(repo usecase.SubmissionRepository, senders transport.Senders) *SubmissionService {
	return &SubmissionService{repo: repo, senders: senders}
}

func (s *SubmissionService) CanSendAs(ctx context.Context, mailboxID uuid.UUID, local, host string) (bool, error) {
	return s.repo.AccountCanSendAs(ctx, mailboxID, local, host)
}

func (s *SubmissionService) RecipientExists(ctx context.Context, local, host string) (bool, error) {
	targets, err := s.repo.ResolveRecipient(ctx, local, host)
	return len(targets) > 0, err
}

func (s *SubmissionService) Submit(ctx context.Context, id uuid.UUID, from string, to []string, subject string, raw []byte, messageID string) error {
	return s.repo.OutboundSubmit(ctx, id, from, to, subject, raw, messageID)
}

func (s *SubmissionService) Receive(ctx context.Context, from string, raw []byte, to []string) error {
	return delivery.Inbound(ctx, s.repo, s.senders, from, raw, to)
}
