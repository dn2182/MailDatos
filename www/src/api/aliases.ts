import { api } from "./client";

export interface Alias {
  id: string;
  domain_id: string;
  domain_name: string;
  local_part: string;
  target_mailbox_id: string | null;
  target_mailbox: string | null;
  target_external: string | null;
  is_active: boolean;
}

export function listAliases(params?: {
  domain_id?: string;
  mailbox_id?: string;
}): Promise<Alias[]> {
  const q = new URLSearchParams();
  if (params?.domain_id) q.set("domain_id", params.domain_id);
  if (params?.mailbox_id) q.set("mailbox_id", params.mailbox_id);
  const qs = q.toString();
  return api<Alias[]>(`/aliases${qs ? `?${qs}` : ""}`);
}

export function createAlias(input: {
  domain_id: string;
  local_part: string;
  target_mailbox_id?: string;
  target_external?: string;
}): Promise<{ id: string }> {
  return api<{ id: string }>("/aliases", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function deleteAlias(id: string): Promise<void> {
  return api<void>(`/aliases/${id}`, { method: "DELETE" });
}
