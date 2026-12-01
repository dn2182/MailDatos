import { api } from "./client";

/** A row in the Resend webhook ledger (`sp_webhook_list_recent`). */
export interface WebhookEvent {
  id: string;
  event_id: string;
  event_type: string;
  processed: boolean;
  /** null unless processing recorded a failure. */
  error: string | null;
  received_at: string;
}

/** GET /events?limit=100 — the recent webhook event ledger. */
export function listEvents(limit = 100): Promise<WebhookEvent[]> {
  return api<WebhookEvent[]>(`/events?limit=${limit}`);
}
