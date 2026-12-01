package testdb

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/adapter/repository"
	"github.com/dn2182/MailDatos/api/internal/infrastructure/postgres"
)

func Connect(ctx context.Context, url string) (*repository.Store, error) {
	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		return nil, err
	}
	return repository.New(pool), nil
}
