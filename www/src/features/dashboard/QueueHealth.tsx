import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { cn } from "@/lib/cn";
import type { DashboardStats } from "@/api/dashboard";

function Metric({
  label,
  value,
  danger,
}: {
  label: string;
  value: number;
  danger?: boolean;
}) {
  return (
    <div className="flex items-center justify-between">
      <span className="text-sm text-fg-muted">{label}</span>
      <span
        className={cn(
          "text-sm font-semibold tabular-nums",
          danger && value > 0 ? "text-red-600 dark:text-red-400" : "text-fg",
        )}
      >
        {value}
      </span>
    </div>
  );
}

export function QueueHealth({ stats }: { stats: DashboardStats }) {
  const notFunctional = Math.max(
    0,
    stats.domains_total - stats.domains_verified,
  );

  return (
    <Card>
      <CardHeader>
        <CardTitle>Queue &amp; delivery health</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {notFunctional > 0 && (
          <div className="rounded-md border border-amber-500/25 bg-amber-500/15 px-3 py-2 text-sm text-amber-700 dark:text-amber-300">
            {notFunctional} domain{notFunctional === 1 ? "" : "s"} not fully
            functional — check DNS on the Domains page.
          </div>
        )}
        <Metric label="Outbound queued" value={stats.outbound_queued} />
        <Metric label="Outbound failed" value={stats.outbound_failed} danger />
        <Metric label="Inbound (last 24h)" value={stats.inbound_last_24h} />
        <Metric
          label="Webhook errors (last 24h)"
          value={stats.webhook_errors_last_24h}
          danger
        />
      </CardContent>
    </Card>
  );
}
