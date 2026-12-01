import { api } from "./client";

/** Lifecycle of an outbound message in the send queue. */
export type OutboundStatus =
  | "queued"
  | "sending"
  | "sent"
  | "delivered"
  | "failed"
  | "bounced";

/** Delivery backend a message was sent through — null until stamped at send. */
export type Transport = "resend" | "direct" | "local";

export interface OutboundMessage {
  id: string;
  mailbox_id: string;
  from_addr: string;
  to_addrs: string[];
  subject: string;
  status: OutboundStatus;
  transport: Transport | null;
  resend_email_id: string | null;
  attempts: number;
  last_error: string | null;
  queued_at: string;
  sent_at: string | null;
}

/** Per-recipient delivery state on a direct-transport message. */
export type RecipientStatus = "pending" | "sent" | "deferred" | "bounced";

export interface OutboundRecipient {
  rcpt: string;
  status: RecipientStatus;
  attempts: number;
  last_code: number | null;
  last_error: string | null;
  updated_at: string;
}

/** GET /queue?status=&limit=100 — optional status filter. */
export function listQueue(status?: OutboundStatus): Promise<OutboundMessage[]> {
  const qs = status ? `?status=${encodeURIComponent(status)}` : "";
  return api<OutboundMessage[]>(`/queue${qs}`);
}

/** GET /queue/{id}/recipients — per-recipient state for a direct-transport message. */
export function listQueueRecipients(id: string): Promise<OutboundRecipient[]> {
  return api<OutboundRecipient[]>(`/queue/${id}/recipients`);
}

/** POST /queue/{id}/retry — re-queues a failed/bounced message (204). */
export function retryQueued(id: string): Promise<void> {
  return api<void>(`/queue/${id}/retry`, { method: "POST" });
}
