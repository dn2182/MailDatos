import { useQuery } from "@tanstack/react-query";
import { getMailboxStats } from "@/api/mailboxes";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";

/** 30-day sent/received activity as a lightweight CSS bar chart (no chart lib). */
export function ActivityChart({ mailboxId }: { mailboxId: string }) {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["mailbox", mailboxId, "stats"],
    queryFn: () => getMailboxStats(mailboxId, 30),
    enabled: !!mailboxId,
  });

  const max = Math.max(
    1,
    ...(data?.map((d) => Math.max(d.sent_count, d.received_count)) ?? [1]),
  );

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <CardTitle>Activity (30 days)</CardTitle>
        <div className="flex items-center gap-3 text-xs text-fg-muted">
          <span className="flex items-center gap-1">
            <span className="inline-block h-2 w-2 rounded-sm bg-brand-600" />
            Sent
          </span>
          <span className="flex items-center gap-1">
            <span className="inline-block h-2 w-2 rounded-sm bg-green-500" />
            Received
          </span>
        </div>
      </CardHeader>
      <CardContent>
        {isLoading && <LoadingState />}
        {error && <ErrorState error={error} onRetry={() => refetch()} />}
        {data && data.length === 0 && (
          <EmptyState title="No activity in this period" />
        )}
        {data && data.length > 0 && (
          <div className="flex h-40 items-end gap-1">
            {data.map((d) => (
              <div
                key={d.day}
                className="group flex flex-1 flex-col items-center justify-end gap-0.5"
                title={`${d.day}: ${d.sent_count} sent, ${d.received_count} received`}
              >
                <div className="flex h-full w-full items-end justify-center gap-0.5">
                  <div
                    className="w-1/2 rounded-t bg-brand-600"
                    style={{
                      height: `${(d.sent_count / max) * 100}%`,
                    }}
                  />
                  <div
                    className="w-1/2 rounded-t bg-green-500"
                    style={{
                      height: `${(d.received_count / max) * 100}%`,
                    }}
                  />
                </div>
              </div>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
