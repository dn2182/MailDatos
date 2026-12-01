import { api } from "./client";

export type Transport = "resend" | "direct";

export interface Domain {
  id: string;
  name: string;
  /**
   * Optional until the API's Track A wiring lands (sp_domain_get/list
   * already select it, but the handler doesn't marshal it yet) — callers
   * should fall back to "resend" rather than assume the field is present.
   */
  transport?: Transport;
  resend_domain_id: string | null;
  outbound_status: string;
  inbound_status: string;
  dns_ok: boolean;
  dns_last_checked_at: string | null;
  is_active: boolean;
  mailbox_count: number;
  alias_of: string | null;
  alias_of_name: string | null;
  created_at: string;
}

/** One entry in a stored dns_results sweep (expected vs. found). */
export interface DnsCheck {
  record: string;
  type: string;
  name: string;
  expected: string;
  found: string;
  ok: boolean;
}

export interface DnsResults {
  checked_at: string;
  checks: DnsCheck[];
}

export interface DomainDetail extends Domain {
  dns_results: DnsResults | null;
}

/** A required DNS record the operator must publish (GET /domains/{id}/records). */
export interface DnsRecord {
  record: string;
  type: string;
  name: string;
  value: string;
  priority?: number;
  status: string;
}

export function listDomains(): Promise<Domain[]> {
  return api<Domain[]>("/domains");
}

export function getDomain(id: string): Promise<DomainDetail> {
  return api<DomainDetail>(`/domains/${id}`);
}

export function createDomain(input: {
  name: string;
  alias_of_domain_id?: string;
}): Promise<DomainDetail> {
  return api<DomainDetail>("/domains", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

/** Permanent removal — refuses (409) while the domain still has mailboxes, aliases, groups, or alias-domain children. */
export function deleteDomain(id: string): Promise<void> {
  return api<void>(`/domains/${id}`, { method: "DELETE" });
}

/** Soft off — mailboxes/aliases on the domain stop routing, row stays. */
export function deactivateDomain(id: string): Promise<void> {
  return api<void>(`/domains/${id}/deactivate`, { method: "POST" });
}

/**
 * Edit domain settings (the name is immutable). Omit a field to leave it
 * unchanged; pass `alias_of: null` to un-alias (make it a real domain).
 */
export function updateDomain(
  id: string,
  input: { alias_of?: string | null; is_active?: boolean },
): Promise<void> {
  return api<void>(`/domains/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function checkDomainDns(id: string): Promise<DomainDetail> {
  return api<DomainDetail>(`/domains/${id}/dns-check`, { method: "POST" });
}

export function getDomainRecords(id: string): Promise<DnsRecord[]> {
  return api<DnsRecord[]>(`/domains/${id}/records`);
}

/**
 * Flips outbound/inbound transport for the domain. Switching to "direct"
 * requires an active DKIM key and green server readiness — the API rejects
 * with 409 naming what's missing. Switching back to "resend" always succeeds.
 */
export function setDomainTransport(
  id: string,
  transport: Transport,
  force = false,
): Promise<void> {
  return api<void>(`/domains/${id}/transport`, {
    method: "PATCH",
    body: JSON.stringify({ transport, force }),
  });
}

/** Generates (or rotates) the domain's DKIM signing key and returns the DNS record to publish. */
export function generateDkimKey(id: string): Promise<DnsRecord> {
  return api<DnsRecord>(`/domains/${id}/dkim`, { method: "POST" });
}
