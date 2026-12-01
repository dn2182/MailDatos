import { api } from "./client";

export interface Ban {
  id: string;
  ip: string;
  reason: string;
  source: string;
  fail_count: number;
  banned_at: string;
  /** null = permanent ban. */
  banned_until: string | null;
  lifted_at: string | null;
}

export interface AuthLogEntry {
  id: string;
  ip: string;
  protocol: string;
  username: string;
  success: boolean;
  attempted_at: string;
}

/**
 * One row from `sp_audit_list` (db.AuditLogRow) — the admin mutation trail
 * recorded by `sp_audit_add`. `details` is arbitrary jsonb (`{}` when the
 * call site passed no details).
 */
export interface AuditLogEntry {
  id: number;
  admin_user_id: string | null;
  /** Resolved by the backend join; null if the admin account was removed. */
  admin_email: string | null;
  action: string;
  entity: string;
  entity_id: string | null;
  details: unknown;
  created_at: string;
}

export interface CreateBanInput {
  ip: string;
  reason: string;
  /** absent/0 = permanent. */
  duration_minutes?: number;
}

/** GET /security/bans?active_only= */
export function listBans(activeOnly: boolean): Promise<Ban[]> {
  return api<Ban[]>(`/security/bans?active_only=${activeOnly}`);
}

/** POST /security/bans → 201 { banned_until }. */
export function createBan(
  input: CreateBanInput,
): Promise<{ banned_until: string | null }> {
  return api<{ banned_until: string | null }>("/security/bans", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** DELETE /security/bans/{ip} — lifts all active bans for the IP (204). */
export function liftBan(ip: string): Promise<void> {
  return api<void>(`/security/bans/${encodeURIComponent(ip)}`, {
    method: "DELETE",
  });
}

/** GET /security/auth-log?ip=&limit=100 — optional IP filter. */
export function listAuthLog(ip?: string): Promise<AuthLogEntry[]> {
  const qs = ip ? `?ip=${encodeURIComponent(ip)}` : "";
  return api<AuthLogEntry[]>(`/security/auth-log${qs}`);
}

/** GET /security/audit-log?entity=&limit=100 — optional entity filter. */
export function listAuditLog(entity?: string): Promise<AuditLogEntry[]> {
  const qs = entity ? `?entity=${encodeURIComponent(entity)}` : "";
  return api<AuditLogEntry[]>(`/security/audit-log${qs}`);
}
