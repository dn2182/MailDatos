import { Badge, type BadgeProps } from "@/components/ui/badge";
import type { RecipientStatus } from "@/api/queue";

const TONE: Record<RecipientStatus, BadgeProps["variant"]> = {
  pending: "default",
  sent: "success",
  deferred: "warning",
  bounced: "danger",
};

export function RecipientStatusBadge({ status }: { status: RecipientStatus }) {
  return <Badge variant={TONE[status]}>{status}</Badge>;
}
