import { api } from "./client";

export interface Mailbox {
  id: string;
  email: string;
  /** All three are null for a dormant panel-only admin (domain not hosted yet). */
  domain_id: string | null;
  domain_name: string | null;
  local_part: string | null;
  display_name: string;
  quota_gb: number;
  used_gb: number;
  forward_to: string;
  forward_keep_copy: boolean;
  daily_send_limit: number;
  daily_receive_limit: number;
  max_message_mb: number;
  sent_today: number;
  received_today: number;
  last_login_at: string | null;
  is_active: boolean;
  is_admin: boolean;
  /** null = super admin or not an admin; set = domain admin for that domain. */
  admin_domain_id: string | null;
  admin_domain_name: string | null;
  created_at: string;
}

export interface Autoreply {
  enabled: boolean;
  subject: string;
  body: string;
  starts_at: string | null;
  ends_at: string | null;
}

export interface MailboxStat {
  day: string;
  sent_count: number;
  received_count: number;
}

export function listMailboxes(domainId?: string): Promise<Mailbox[]> {
  const q = domainId ? `?domain_id=${encodeURIComponent(domainId)}` : "";
  return api<Mailbox[]>(`/mailboxes${q}`);
}

export function createMailbox(input: {
  domain_id: string;
  local_part: string;
  password: string;
  display_name?: string;
  quota_gb?: number;
  aliases?: { local_part: string; domain_id: string }[];
}): Promise<{ id: string }> {
  return api<{ id: string }>("/mailboxes", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateMailbox(
  id: string,
  input: { display_name?: string },
): Promise<void> {
  return api<void>(`/mailboxes/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function updateMailboxPassword(
  id: string,
  password: string,
): Promise<void> {
  return api<void>(`/mailboxes/${id}/password`, {
    method: "PATCH",
    body: JSON.stringify({ password }),
  });
}

export function updateMailboxQuota(id: string, quotaGb: number): Promise<void> {
  return api<void>(`/mailboxes/${id}/quota`, {
    method: "PATCH",
    body: JSON.stringify({ quota_gb: quotaGb }),
  });
}

export function updateMailboxLimits(
  id: string,
  input: {
    daily_send_limit?: number;
    daily_receive_limit?: number;
    max_message_mb?: number;
  },
): Promise<void> {
  return api<void>(`/mailboxes/${id}/limits`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function updateMailboxForward(
  id: string,
  input: { forward_to: string; keep_copy: boolean },
): Promise<void> {
  return api<void>(`/mailboxes/${id}/forward`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function updateMailboxActive(
  id: string,
  isActive: boolean,
): Promise<void> {
  return api<void>(`/mailboxes/${id}/active`, {
    method: "PATCH",
    body: JSON.stringify({ is_active: isActive }),
  });
}

/**
 * Permanent, full erasure — removes the account, its stored folders/messages,
 * aliases pointing to it, group memberships, and outbound send history.
 */
export function deleteMailbox(id: string): Promise<void> {
  return api<void>(`/mailboxes/${id}`, { method: "DELETE" });
}

export function getAutoreply(id: string): Promise<Autoreply> {
  return api<Autoreply>(`/mailboxes/${id}/autoreply`);
}

export function putAutoreply(id: string, input: Autoreply): Promise<void> {
  return api<void>(`/mailboxes/${id}/autoreply`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export function getMailboxStats(
  id: string,
  days = 30,
): Promise<MailboxStat[]> {
  return api<MailboxStat[]>(`/mailboxes/${id}/stats?days=${days}`);
}
