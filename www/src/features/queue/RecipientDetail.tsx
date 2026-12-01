import { useQuery } from "@tanstack/react-query";
import { listQueueRecipients } from "@/api/queue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ErrorState } from "@/components/shared/ErrorState";
import { TableSkeleton } from "@/components/shared/TableSkeleton";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { RecipientStatusBadge } from "./RecipientStatusBadge";

/** Per-recipient outbound state for a direct-transport message. */
export function RecipientDetail({ messageId }: { messageId: string }) {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["queue-recipients", messageId],
    queryFn: () => listQueueRecipients(messageId),
  });

  if (isLoading) return <TableSkeleton rows={2} columns={5} />;
  if (error) return <ErrorState error={error} onRetry={() => refetch()} />;
  if (!data || data.length === 0) {
    return (
      <p className="p-3 text-xs text-fg-muted">
        No per-recipient state recorded for this message yet.
      </p>
    );
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Recipient</TableHead>
          <TableHead>Status</TableHead>
          <TableHead className="text-right">Attempts</TableHead>
          <TableHead>Last SMTP code / error</TableHead>
          <TableHead>Updated</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {data.map((r) => (
          <TableRow key={r.rcpt}>
            <TableCell className="max-w-[16rem] truncate font-mono text-xs">
              {r.rcpt}
            </TableCell>
            <TableCell>
              <RecipientStatusBadge status={r.status} />
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {r.attempts}
            </TableCell>
            <TableCell className="max-w-[20rem] truncate text-xs text-fg-muted">
              {r.last_code ?? r.last_error ? (
                <>
                  {r.last_code && <span className="font-mono">{r.last_code}</span>}
                  {r.last_code && r.last_error && " — "}
                  {r.last_error}
                </>
              ) : (
                "—"
              )}
            </TableCell>
            <TableCell className="whitespace-nowrap text-fg-muted">
              <RelativeTime iso={r.updated_at} />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
