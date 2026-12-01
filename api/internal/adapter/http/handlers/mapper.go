package handlers

import (
	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/readiness"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
	"github.com/dn2182/MailDatos/api/internal/dto/response"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
)

func mapDKIMKeyListRow(v domain.DKIMKeyListRow) response.DKIMKeyListRow {
	return response.DKIMKeyListRow{
		ID:        v.ID,
		DomainID:  v.DomainID,
		Selector:  v.Selector,
		Algorithm: v.Algorithm,
		PublicTXT: v.PublicTXT,
		IsActive:  v.IsActive,
		Status:    v.Status,
		CreatedAt: v.CreatedAt,
		RotatedAt: v.RotatedAt,
	}
}

func mapResendAPIKeyRow(v domain.ResendAPIKeyRow) response.ResendAPIKeyRow {
	return response.ResendAPIKeyRow{
		ID:        v.ID,
		Label:     v.Label,
		DomainID:  v.DomainID,
		Status:    v.Status,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
		RevokedAt: v.RevokedAt,
	}
}

func mapBanRow(v domain.BanRow) response.BanRow {
	return response.BanRow{
		ID:          v.ID,
		IP:          v.IP,
		Reason:      v.Reason,
		Source:      v.Source,
		FailCount:   v.FailCount,
		BannedAt:    v.BannedAt,
		BannedUntil: v.BannedUntil,
		LiftedAt:    v.LiftedAt,
	}
}

func mapDashboardStats(v domain.DashboardStats) response.DashboardStats {
	return response.DashboardStats{
		DomainsTotal:         v.DomainsTotal,
		DomainsVerified:      v.DomainsVerified,
		MailboxesTotal:       v.MailboxesTotal,
		StorageUsedGB:        v.StorageUsedGB,
		SentToday:            v.SentToday,
		ReceivedToday:        v.ReceivedToday,
		OutboundQueued:       v.OutboundQueued,
		OutboundFailed:       v.OutboundFailed,
		InboundLast24h:       v.InboundLast24h,
		WebhookErrorsLast24h: v.WebhookErrorsLast24h,
	}
}

func mapAccountStatRow(v domain.AccountStatRow) response.AccountStatRow {
	return response.AccountStatRow{Day: v.Day, SentCount: v.SentCount, ReceivedCount: v.ReceivedCount}
}

func mapAutoreplyRow(v domain.AutoreplyRow) response.AutoreplyRow {
	return response.AutoreplyRow{Enabled: v.Enabled, Subject: v.Subject, Body: v.Body, StartsAt: v.StartsAt, EndsAt: v.EndsAt}
}

func mapGroupRow(v domain.GroupRow) response.GroupRow {
	return response.GroupRow{
		ID:          v.ID,
		DomainID:    v.DomainID,
		DomainName:  v.DomainName,
		LocalPart:   v.LocalPart,
		DisplayName: v.DisplayName,
		IsActive:    v.IsActive,
		MemberCount: v.MemberCount,
		CreatedAt:   v.CreatedAt,
	}
}

func mapGroupDetailRow(v domain.GroupDetailRow) response.GroupDetailRow {
	return response.GroupDetailRow{
		ID:          v.ID,
		DomainID:    v.DomainID,
		DomainName:  v.DomainName,
		LocalPart:   v.LocalPart,
		DisplayName: v.DisplayName,
		IsActive:    v.IsActive,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
		Members:     v.Members,
	}
}

func mapAuthAttemptRow(v domain.AuthAttemptRow) response.AuthAttemptRow {
	return response.AuthAttemptRow{ID: v.ID, IP: v.IP, Protocol: v.Protocol, Username: v.Username, Success: v.Success, AttemptedAt: v.AttemptedAt}
}

func mapAliasRow(v domain.AliasRow) response.AliasRow {
	return response.AliasRow{
		ID:              v.ID,
		DomainID:        v.DomainID,
		DomainName:      v.DomainName,
		LocalPart:       v.LocalPart,
		TargetMailboxID: v.TargetMailboxID,
		TargetMailbox:   v.TargetMailbox,
		TargetExternal:  v.TargetExternal,
		IsActive:        v.IsActive,
	}
}

func mapWebhookEventRow(v domain.WebhookEventRow) response.WebhookEventRow {
	return response.WebhookEventRow{
		ID:         v.ID,
		EventID:    v.EventID,
		EventType:  v.EventType,
		Processed:  v.Processed,
		Error:      v.Error,
		ReceivedAt: v.ReceivedAt,
	}
}

func mapAccountRow(v domain.AccountRow) response.AccountRow {
	return response.AccountRow{
		ID:                v.ID,
		Email:             v.Email,
		DomainID:          v.DomainID,
		DomainName:        v.DomainName,
		LocalPart:         v.LocalPart,
		DisplayName:       v.DisplayName,
		QuotaGB:           v.QuotaGB,
		UsedGB:            v.UsedGB,
		ForwardTo:         v.ForwardTo,
		ForwardKeepCopy:   v.ForwardKeepCopy,
		DailySendLimit:    v.DailySendLimit,
		DailyReceiveLimit: v.DailyReceiveLimit,
		MaxMessageMB:      v.MaxMessageMB,
		SentToday:         v.SentToday,
		ReceivedToday:     v.ReceivedToday,
		LastLoginAt:       v.LastLoginAt,
		IsActive:          v.IsActive,
		IsAdmin:           v.IsAdmin,
		AdminDomainID:     v.AdminDomainID,
		AdminDomainName:   v.AdminDomainName,
		CreatedAt:         v.CreatedAt,
	}
}

func mapOutboundRcptRow(v domain.OutboundRcptRow) response.OutboundRcptRow {
	return response.OutboundRcptRow{
		Rcpt:      v.Rcpt,
		Status:    v.Status,
		Attempts:  v.Attempts,
		LastCode:  v.LastCode,
		LastError: v.LastError,
		UpdatedAt: v.UpdatedAt,
	}
}

func mapAuditLogRow(v domain.AuditLogRow) response.AuditLogRow {
	return response.AuditLogRow{
		ID:           v.ID,
		AccountID:    v.AccountID,
		AccountEmail: v.AccountEmail,
		Action:       v.Action,
		Entity:       v.Entity,
		EntityID:     v.EntityID,
		Details:      v.Details,
		CreatedAt:    v.CreatedAt,
	}
}

func mapDomainRow(v domain.DomainRow) response.DomainRow {
	return response.DomainRow{
		ID:               v.ID,
		Name:             v.Name,
		AliasOf:          v.AliasOf,
		AliasOfName:      v.AliasOfName,
		Transport:        v.Transport,
		ResendDomainID:   v.ResendDomainID,
		OutboundStatus:   v.OutboundStatus,
		InboundStatus:    v.InboundStatus,
		DNSOk:            v.DNSOk,
		DNSLastCheckedAt: v.DNSLastCheckedAt,
		IsActive:         v.IsActive,
		MailboxCount:     v.MailboxCount,
		CreatedAt:        v.CreatedAt,
	}
}

func mapOutboundRow(v domain.OutboundRow) response.OutboundRow {
	return response.OutboundRow{
		ID:            v.ID,
		MailboxID:     v.MailboxID,
		FromAddr:      v.FromAddr,
		ToAddrs:       v.ToAddrs,
		Subject:       v.Subject,
		Status:        v.Status,
		Transport:     v.Transport,
		ResendEmailID: v.ResendEmailID,
		Attempts:      v.Attempts,
		LastError:     v.LastError,
		QueuedAt:      v.QueuedAt,
		SentAt:        v.SentAt,
	}
}

func mapRows[A, B any](items []A, convert func(A) B) []B {
	if items == nil {
		return nil
	}
	out := make([]B, len(items))
	for i, v := range items {
		out[i] = convert(v)
	}
	return out
}

func mapDomainDetail(v domain.DomainDetail) response.DomainDetail {
	return response.DomainDetail{
		ID:               v.ID,
		Name:             v.Name,
		AliasOf:          v.AliasOf,
		AliasOfName:      v.AliasOfName,
		Transport:        v.Transport,
		ResendDomainID:   v.ResendDomainID,
		OutboundStatus:   v.OutboundStatus,
		InboundStatus:    v.InboundStatus,
		DNSOk:            v.DNSOk,
		DNSLastCheckedAt: v.DNSLastCheckedAt,
		IsActive:         v.IsActive,
		MailboxCount:     v.MailboxCount,
		CreatedAt:        v.CreatedAt,
		DNSResults:       v.DNSResults,
	}
}

func mapBanCreateResponse(v domain.BanCreateResponse) response.BanCreateResponse {
	return response.BanCreateResponse{BannedUntil: v.BannedUntil}
}

func mapResendSettingsResponse(v domain.ResendSettingsResponse) response.ResendSettingsResponse {
	return response.ResendSettingsResponse{WebhookSecretConfigured: v.WebhookSecretConfigured, WebhookSecretSource: v.WebhookSecretSource}
}

func mapResendUpdateResponse(v domain.ResendUpdateResponse) response.ResendUpdateResponse {
	return response.ResendUpdateResponse{Saved: v.Saved}
}

func mapLoginResponse(v domain.LoginResponse) response.LoginResponse {
	return response.LoginResponse{
		Token:           v.Token,
		DisplayName:     v.DisplayName,
		IsAdmin:         v.IsAdmin,
		AdminDomainID:   v.AdminDomainID,
		AdminDomainName: v.AdminDomainName,
		WebmailURL:      v.WebmailURL,
	}
}

func mapOptional[A, B any](v *A, convert func(A) B) *B {
	if v == nil {
		return nil
	}
	r := convert(*v)
	return &r
}

func mapRecord(v provider.Record) response.Record { return response.Record(v) }
func mapReadiness(v readiness.Report) response.ReadinessReport {
	return response.ReadinessReport{CheckedAt: v.CheckedAt, Ready: v.Ready, Warmup: v.Warmup, Checks: mapRows(v.Checks, func(c readiness.Check) response.Check {
		return response.Check{Name: c.Name, Status: response.Status(c.Status), Detail: c.Detail}
	})}
}

func mailboxCommand(req request.MailboxCreateRequest) domain.MailboxCreateRequest {
	aliases := make([]domain.MailboxAliasRequest, len(req.Aliases))
	for i, a := range req.Aliases {
		aliases[i] = domain.MailboxAliasRequest(a)
	}
	return domain.MailboxCreateRequest{DomainID: req.DomainID, LocalPart: req.LocalPart, Password: req.Password, DisplayName: req.DisplayName, QuotaGB: req.QuotaGB, Aliases: aliases}
}
