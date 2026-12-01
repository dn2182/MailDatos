import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { formatDate } from "@/lib/format";
import { cn } from "@/lib/cn";

function relativeLabel(iso: string): string {
  const diffSec = Math.round((Date.now() - new Date(iso).getTime()) / 1000);
  const abs = Math.abs(diffSec);
  const suffix = diffSec >= 0 ? "ago" : "from now";

  if (abs < 10) return "just now";
  if (abs < 60) return `${abs}s ${suffix}`;
  const diffMin = Math.round(abs / 60);
  if (diffMin < 60) return `${diffMin}m ${suffix}`;
  const diffHour = Math.round(diffMin / 60);
  if (diffHour < 24) return `${diffHour}h ${suffix}`;
  const diffDay = Math.round(diffHour / 24);
  if (diffDay < 30) return `${diffDay}d ${suffix}`;
  const diffMonth = Math.round(diffDay / 30);
  if (diffMonth < 12) return `${diffMonth}mo ${suffix}`;
  const diffYear = Math.round(diffMonth / 12);
  return `${diffYear}y ${suffix}`;
}

/** Relative timestamp (e.g. "2h ago") with the full date on hover. */
export function RelativeTime({
  iso,
  className,
}: {
  iso: string | null | undefined;
  className?: string;
}) {
  if (!iso) return <span className={className}>—</span>;

  return (
    <TooltipProvider delayDuration={200}>
      <Tooltip>
        <TooltipTrigger asChild>
          <span
            className={cn(
              "cursor-help underline decoration-dotted decoration-fg-subtle/40 underline-offset-2",
              className,
            )}
          >
            {relativeLabel(iso)}
          </span>
        </TooltipTrigger>
        <TooltipContent>{formatDate(iso)}</TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
}
