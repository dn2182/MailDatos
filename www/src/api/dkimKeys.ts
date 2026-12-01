import { api } from "./client";

export type DkimKeyStatus = "active" | "inactive" | "revoked";

/**
 * Mirrors db.DKIMKeyListRow (sp_dkim_key_list/get) — private_key is never
 * exposed here, only to the direct-transport signer. No domain_name column
 * exists; resolve it from listDomains() by domain_id.
 */
export interface DkimKey {
  id: string;
  domain_id: string;
  selector: string;
  algorithm: string;
  public_txt: string;
  is_active: boolean;
  status: DkimKeyStatus;
  created_at: string;
  rotated_at: string | null;
}

export function listDkimKeys(): Promise<DkimKey[]> {
  return api<DkimKey[]>("/dkim-keys");
}

/** Selector, algorithm, and the key pair are generated server-side, same as the domain-scoped generate flow. */
export function createDkimKey(input: { domain_id: string }): Promise<DkimKey> {
  return api<DkimKey>("/dkim-keys", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateDkimKey(
  id: string,
  input: { status: DkimKeyStatus },
): Promise<void> {
  return api<void>(`/dkim-keys/${id}`, {
    method: "PUT",
    body: JSON.stringify(input),
  });
}

export function deleteDkimKey(id: string): Promise<void> {
  return api<void>(`/dkim-keys/${id}`, { method: "DELETE" });
}

/** Generates a new key/TXT record for the same domain and selector; the old record stays valid in DNS until removed. */
export function rotateDkimKey(id: string): Promise<DkimKey> {
  return api<DkimKey>(`/dkim-keys/${id}/rotate`, { method: "POST" });
}
