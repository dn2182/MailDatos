import { api } from "./client";

export type ResendKeyStatus = "active" | "disabled" | "revoked";

/**
 * key_value is write-only (sp_resend_key_list/get never select it) — it's
 * only ever sent, never returned. Callers must resolve domain_name
 * themselves (e.g. from listDomains); the row only carries domain_id.
 */
export interface ResendKey {
  id: string;
  label: string;
  domain_id: string | null;
  status: ResendKeyStatus;
  created_at: string;
  updated_at: string;
  revoked_at: string | null;
}

/** Omit domainId to let the server scope the list (domain admins always get their own domain). */
export function listResendKeys(domainId?: string): Promise<ResendKey[]> {
  const query = domainId ? `?domain_id=${encodeURIComponent(domainId)}` : "";
  return api<ResendKey[]>(`/resend-keys${query}`);
}

export function createResendKey(input: {
  label: string;
  key_value: string;
  domain_id: string | null;
  status?: ResendKeyStatus;
}): Promise<ResendKey> {
  return api<ResendKey>("/resend-keys", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** key_value is optional — omit it to keep the currently stored key. */
export function updateResendKey(
  id: string,
  input: {
    label?: string;
    key_value?: string;
    domain_id?: string | null;
    status?: ResendKeyStatus;
  },
): Promise<void> {
  return api<void>(`/resend-keys/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export function deleteResendKey(id: string): Promise<void> {
  return api<void>(`/resend-keys/${id}`, { method: "DELETE" });
}

/** Demotes the current active row for the same slot to disabled and inserts a new active row with the given value. */
export function rotateResendKey(id: string, key_value: string): Promise<ResendKey> {
  return api<ResendKey>(`/resend-keys/${id}/rotate`, {
    method: "POST",
    body: JSON.stringify({ key_value }),
  });
}
