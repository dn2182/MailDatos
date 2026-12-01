package mail

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/usecase"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

type SigningService struct{ repo usecase.SigningRepository }

func NewSigning(repo usecase.SigningRepository) SigningService { return SigningService{repo: repo} }

// Alias domains use their target domain’s signing key.
func (s SigningService) ActiveKey(ctx context.Context, fromDomain string) (*model.DKIMKey, error) {
	d, err := s.repo.DomainLookupByName(ctx, fromDomain)
	if err != nil {
		return nil, err
	}
	domainID := d.ID
	if d.AliasOf != nil {
		domainID = *d.AliasOf
	}
	return s.repo.DKIMKeyGetActive(ctx, domainID)
}
