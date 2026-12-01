import { StatCard } from "@/components/shared/StatCard";
import { formatSizeGB } from "@/lib/format";
import type { DashboardStats } from "@/api/dashboard";

export function StatCards({ stats }: { stats: DashboardStats }) {
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <StatCard
        label="Domains"
        value={stats.domains_total}
        hint={`${stats.domains_verified} verified`}
        to="/domains"
        tone={
          stats.domains_verified < stats.domains_total ? "warning" : "success"
        }
      />
      <StatCard label="Mailboxes" value={stats.mailboxes_total} to="/mailboxes" />
      <StatCard label="Storage used" value={formatSizeGB(stats.storage_used_gb)} />
      <StatCard
        label="Mail today"
        value={`${stats.sent_today} / ${stats.received_today}`}
        hint="sent / received"
      />
    </div>
  );
}
