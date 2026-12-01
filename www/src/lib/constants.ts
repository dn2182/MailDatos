export type StatusTone = "success" | "warning" | "danger" | "default";

/** Maps a backend status string to a Badge tone. */
export function statusTone(status: string): StatusTone {
  switch (status.toLowerCase()) {
    case "verified":
    case "active":
    case "ok":
      return "success";
    case "pending":
    case "checking":
    case "warn":
    case "disabled":
      return "warning";
    case "failed":
    case "error":
    case "not_started":
    case "fail":
    case "revoked":
      return "danger";
    default:
      return "default";
  }
}

/** Display labels for readiness.Check.Name (GET /server/readiness). */
export const READINESS_CHECK_LABELS: Record<string, string> = {
  port25_egress: "Port 25 egress",
  ptr_rdns: "PTR / reverse DNS",
  helo_identity: "HELO identity",
  mx_listener: "MX listener",
  blacklist: "Blacklist (DNSBL)",
};
