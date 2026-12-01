package panel

import (
	"testing"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

func TestCanManageAccount(t *testing.T) {
	domainA := uuid.New()
	domainB := uuid.New()
	tests := []struct {
		name  string
		scope *uuid.UUID
		info  *domain.AccountAccessInfoRow
		want  bool
	}{
		{"super admin may manage administrators", nil, &domain.AccountAccessInfoRow{DomainID: &domainA, IsAdmin: true}, true},
		{"domain admin may manage regular user in scope", &domainA, &domain.AccountAccessInfoRow{DomainID: &domainA}, true},
		{"domain admin may not manage regular user outside scope", &domainA, &domain.AccountAccessInfoRow{DomainID: &domainB}, false},
		{"domain admin may not manage super admin in scope", &domainA, &domain.AccountAccessInfoRow{DomainID: &domainA, IsAdmin: true}, false},
		{"domain admin may not manage another domain admin in scope", &domainA, &domain.AccountAccessInfoRow{DomainID: &domainA, IsAdmin: true}, false},
		{"domain admin may not manage dormant account", &domainA, &domain.AccountAccessInfoRow{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := canManageAccount(tt.scope, tt.info); got != tt.want {
				t.Fatalf("canManageAccount() = %v, want %v", got, tt.want)
			}
		})
	}
}
