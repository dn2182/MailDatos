import { api } from "./client";

export interface DashboardStats {
  domains_total: number;
  domains_verified: number;
  mailboxes_total: number;
  storage_used_gb: number;
  sent_today: number;
  received_today: number;
  outbound_queued: number;
  outbound_failed: number;
  inbound_last_24h: number;
  webhook_errors_last_24h: number;
}

export function getDashboard(): Promise<DashboardStats> {
  return api<DashboardStats>("/dashboard");
}
