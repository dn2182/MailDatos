import { api } from "./client";

export type ReadinessStatus = "ok" | "warn" | "fail";

export interface ReadinessCheck {
  name: string;
  status: ReadinessStatus;
  detail: string;
}

export interface ReadinessReport {
  checked_at: string;
  /** Gates the direct-transport switch — true only when every non-warn-only check passes. */
  ready: boolean;
  checks: ReadinessCheck[];
  warmup_notice: string;
}

/**
 * GET /server/readiness — live probes for the operational prerequisites of
 * direct transport: port-25 egress, PTR/rDNS, HELO identity, MX listener,
 * and an optional DNSBL courtesy check (warn-only, never gates readiness).
 */
export function getServerReadiness(): Promise<ReadinessReport> {
  return api<ReadinessReport>("/server/readiness");
}

/** Shared react-query key — the Security page panel and the domain transport switch dialog both read this. */
export const READINESS_QUERY_KEY = ["server-readiness"];
