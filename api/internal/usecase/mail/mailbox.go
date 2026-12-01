package mail

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase"
)

const folderLimit = 100000

type MailboxService struct{ repo usecase.MailboxRepository }

func NewMailbox(repo usecase.MailboxRepository) *MailboxService { return &MailboxService{repo: repo} }
func (s *MailboxService) FindFolder(ctx context.Context, mailboxID uuid.UUID, name string) (*domain.FolderRow, error) {
	folders, err := s.Folders(ctx, mailboxID)
	if err != nil {
		return nil, err
	}
	for i := range folders {
		f := &folders[i]
		if f.Name == name || (strings.EqualFold(name, "INBOX") && strings.EqualFold(f.Name, "INBOX")) {
			return f, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (s *MailboxService) Folders(ctx context.Context, id uuid.UUID) ([]domain.FolderRow, error) {
	return s.repo.FolderList(ctx, id)
}

func (s *MailboxService) Messages(ctx context.Context, folder uuid.UUID) ([]domain.MessageRow, error) {
	return s.repo.MessageList(ctx, folder, 1, nil, folderLimit)
}

func (s *MailboxService) CreateFolder(ctx context.Context, id uuid.UUID, name string) error {
	_, err := s.repo.FolderCreate(ctx, id, name)
	return err
}

func (s *MailboxService) Raw(ctx context.Context, folder uuid.UUID, uid int64) ([]byte, error) {
	return s.repo.MessageGetRaw(ctx, folder, uid)
}

func (s *MailboxService) SetFlags(ctx context.Context, folder uuid.UUID, uid int64, seen, answered, flagged, deleted, draft *bool, keywords []string) error {
	return s.repo.MessageSetFlags(ctx, folder, uid, seen, answered, flagged, deleted, draft, keywords)
}

func (s *MailboxService) Expunge(ctx context.Context, folder uuid.UUID) ([]int64, error) {
	return s.repo.FolderExpunge(ctx, folder)
}

func (s *MailboxService) Move(ctx context.Context, src uuid.UUID, uid int64, dst uuid.UUID) (int64, error) {
	return s.repo.MessageMove(ctx, src, uid, dst)
}

func (s *MailboxService) Search(ctx context.Context, folder uuid.UUID, query string) ([]int64, error) {
	return s.repo.MessageSearch(ctx, folder, query, folderLimit)
}

func (s *MailboxService) Append(ctx context.Context, message domain.MessageInsertParams, answered, flagged, deleted bool, keywords []string) (int64, error) {
	return s.repo.MessageAppend(ctx, message, answered, flagged, deleted, keywords)
}
