package repository

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/infrastructure/postgres"
)

func connectTestStore(ctx context.Context, url string) (*Store, error) {
	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		return nil, err
	}
	return New(pool), nil
}
