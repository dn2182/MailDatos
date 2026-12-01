//go:build dbsmoke

package queue

import (
	"github.com/dn2182/MailDatos/api/internal/adapter/direct"
	"github.com/dn2182/MailDatos/api/internal/adapter/repository"
	"github.com/dn2182/MailDatos/api/internal/adapter/resendsender"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

func newTestWorker(store *repository.Store, keys provider.Provider, helo, override string) *Worker {
	return NewWorker(store, transport.Senders{Resend: resendsender.New(keys), Direct: direct.New(mail.NewSigning(store), helo, override)})
}
