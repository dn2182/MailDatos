package repository

import (
	"context"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

func (s *Store) DashboardStats(ctx context.Context) (*model.DashboardStats, error) {
	var d model.DashboardStats
	err := s.pool.QueryRow(ctx,
		`SELECT domains_total, domains_verified, mailboxes_total, storage_used_gb,
		        sent_today, received_today, outbound_queued, outbound_failed,
		        inbound_last_24h, webhook_errors_last_24h
		 FROM sp_dashboard_stats()`).Scan(
		&d.DomainsTotal, &d.DomainsVerified, &d.MailboxesTotal, &d.StorageUsedGB,
		&d.SentToday, &d.ReceivedToday, &d.OutboundQueued, &d.OutboundFailed,
		&d.InboundLast24h, &d.WebhookErrorsLast24h)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &d, nil
}
