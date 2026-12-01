import { Skeleton } from "@/components/ui/skeleton";

/**
 * Loading placeholder shaped like a table, for list pages whose column
 * layout is already known — replaces a bare "Loading…" string.
 */
export function TableSkeleton({
  rows = 6,
  columns = 4,
}: {
  rows?: number;
  columns?: number;
}) {
  return (
    <div className="space-y-4 p-4" aria-hidden="true">
      {Array.from({ length: rows }).map((_, r) => (
        <div key={r} className="flex items-center gap-4">
          {Array.from({ length: columns }).map((_, c) => (
            <Skeleton
              key={c}
              className="h-4 flex-1"
              style={{ animationDelay: `${(r * columns + c) * 20}ms` }}
            />
          ))}
        </div>
      ))}
    </div>
  );
}
