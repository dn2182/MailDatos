import { Badge, type BadgeProps } from "@/components/ui/badge";
import type { Transport } from "@/api/queue";

const TONE: Record<Transport, BadgeProps["variant"]> = {
  resend: "default",
  direct: "info",
  local: "success",
};

const LABEL: Record<Transport, string> = {
  resend: "Resend",
  direct: "Direct",
  local: "Local",
};

export function TransportBadge({ transport }: { transport: Transport | null }) {
  if (!transport) return <span className="text-fg-subtle">—</span>;
  return <Badge variant={TONE[transport]}>{LABEL[transport]}</Badge>;
}
