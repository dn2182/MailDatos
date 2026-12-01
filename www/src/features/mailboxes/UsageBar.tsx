import { cn } from "@/lib/cn";
import { formatGB, formatSizeGB } from "@/lib/format";

/** Storage usage bar with color thresholds. quota 0 = unlimited (no bar fill). */
export function UsageBar({
  usedGb,
  quotaGb,
  className,
}: {
  usedGb: number;
  quotaGb: number;
  className?: string;
}) {
  const unlimited = quotaGb === 0;
  const percent = unlimited
    ? 0
    : Math.min(100, Math.round((usedGb / quotaGb) * 100));

  const barColor =
    percent >= 90 ? "bg-red-500" : percent >= 70 ? "bg-amber-500" : "bg-brand-600";

  return (
    <div className={cn("space-y-1", className)}>
      <div className="flex items-center justify-between text-xs text-fg-muted">
        <span>{formatSizeGB(usedGb)} used</span>
        <span>{unlimited ? "unlimited" : `${percent}%`}</span>
      </div>
      <div className="h-2 w-full overflow-hidden rounded-full bg-fg/10">
        {!unlimited && (
          <div
            className={cn("h-full rounded-full transition-all", barColor)}
            style={{ width: `${percent}%` }}
          />
        )}
      </div>
      {!unlimited && (
        <p className="text-xs text-fg-subtle">of {formatGB(quotaGb)}</p>
      )}
    </div>
  );
}
