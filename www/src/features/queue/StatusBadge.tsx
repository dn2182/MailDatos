import { Badge, type BadgeProps } from "@/components/ui/badge";
import type { OutboundStatus } from "@/api/queue";

const TONE: Record<OutboundStatus, BadgeProps["variant"]> = {
  queued: "default",
  sending: "info",
  sent: "success",
  delivered: "success",
  failed: "danger",
  bounced: "danger",
};

export function StatusBadge({ status }: { status: OutboundStatus }) {
  return <Badge variant={TONE[status]}>{status}</Badge>;
}
