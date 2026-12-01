import { Fragment, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { listQueue, retryQueued, type OutboundStatus } from "@/api/queue";
import { ApiError } from "@/api/client";
import { PageHeader } from "@/components/layout/PageHeader";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { TableSkeleton } from "@/components/shared/TableSkeleton";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { toast } from "@/lib/toast";
import { cn } from "@/lib/cn";
import { StatusBadge } from "./StatusBadge";
import { TransportBadge } from "./TransportBadge";
import { RecipientDetail } from "./RecipientDetail";

const STATUSES: OutboundStatus[] = [
  "queued",
  "sending",
  "sent",
  "delivered",
  "failed",
  "bounced",
];

const ALL = "all";

function isRetryable(status: OutboundStatus): boolean {
  return status === "failed" || status === "bounced";
}

export default function QueuePage() {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<string>(ALL);
  const [expanded, setExpanded] = useState<Set<string>>(new Set());

  function toggleExpanded(id: string) {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  const filter = status === ALL ? undefined : (status as OutboundStatus);
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["queue", status],
    queryFn: () => listQueue(filter),
  });

  const retry = useMutation({
    mutationFn: retryQueued,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["queue"] });
      toast({ title: "Message queued for retry", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to retry message",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  return (
    <>
      <PageHeader
        title="Outbound queue"
        description="Live delivery status for messages sent through this server."
        action={
          <Select value={status} onValueChange={setStatus}>
            <SelectTrigger className="w-44">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL}>All statuses</SelectItem>
              {STATUSES.map((s) => (
                <SelectItem key={s} value={s}>
                  {s}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        }
      />
      <Card>
        <CardContent className="p-0">
          {isLoading && <TableSkeleton columns={8} />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && data.length === 0 && (
            <EmptyState
              title="Queue is empty"
              description={
                filter
                  ? `No messages with status "${filter}".`
                  : "No outbound messages are queued right now."
              }
            />
          )}
          {data && data.length > 0 && (
            <TooltipProvider delayDuration={200}>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-8" />
                    <TableHead>From</TableHead>
                    <TableHead>To</TableHead>
                    <TableHead>Subject</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Transport</TableHead>
                    <TableHead className="text-right">Attempts</TableHead>
                    <TableHead>Queued</TableHead>
                    <TableHead className="text-right">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {data.map((m) => {
                    const canExpand = m.transport === "direct";
                    const isExpanded = canExpand && expanded.has(m.id);
                    return (
                      <Fragment key={m.id}>
                        <TableRow>
                          <TableCell className="p-0 text-center">
                            {canExpand && (
                              <button
                                type="button"
                                aria-label={
                                  isExpanded
                                    ? "Hide per-recipient status"
                                    : "Show per-recipient status"
                                }
                                aria-expanded={isExpanded}
                                onClick={() => toggleExpanded(m.id)}
                                className="flex h-9 w-8 items-center justify-center text-fg-muted hover:text-fg"
                              >
                                <span
                                  className={cn(
                                    "inline-block transition-transform",
                                    isExpanded && "rotate-90",
                                  )}
                                >
                                  ›
                                </span>
                              </button>
                            )}
                          </TableCell>
                          <TableCell className="max-w-[14rem] truncate font-mono text-xs">
                            {m.from_addr}
                          </TableCell>
                          <TableCell className="max-w-[16rem] truncate font-mono text-xs">
                            {(m.to_addrs ?? []).join(", ")}
                          </TableCell>
                          <TableCell className="max-w-[18rem] truncate">
                            {m.subject || (
                              <span className="text-fg-subtle">(no subject)</span>
                            )}
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <StatusBadge status={m.status} />
                              {m.last_error && (
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <span className="cursor-help text-xs font-medium text-red-600 underline decoration-dotted dark:text-red-300">
                                      error
                                    </span>
                                  </TooltipTrigger>
                                  <TooltipContent className="max-w-sm break-words">
                                    {m.last_error}
                                  </TooltipContent>
                                </Tooltip>
                              )}
                            </div>
                          </TableCell>
                          <TableCell>
                            <TransportBadge transport={m.transport} />
                          </TableCell>
                          <TableCell className="text-right tabular-nums">
                            {m.attempts}
                          </TableCell>
                          <TableCell className="whitespace-nowrap text-fg-muted">
                            <RelativeTime iso={m.queued_at} />
                          </TableCell>
                          <TableCell className="text-right">
                            {isRetryable(m.status) && (
                              <Button
                                variant="outline"
                                className="h-7 px-3 text-xs"
                                disabled={
                                  retry.isPending && retry.variables === m.id
                                }
                                onClick={() => retry.mutate(m.id)}
                              >
                                {retry.isPending && retry.variables === m.id
                                  ? "Retrying…"
                                  : "Retry"}
                              </Button>
                            )}
                          </TableCell>
                        </TableRow>
                        {isExpanded && (
                          <TableRow>
                            <TableCell colSpan={9} className="bg-fg/[0.02] p-0">
                              <RecipientDetail messageId={m.id} />
                            </TableCell>
                          </TableRow>
                        )}
                      </Fragment>
                    );
                  })}
                </TableBody>
              </Table>
            </TooltipProvider>
          )}
        </CardContent>
      </Card>
    </>
  );
}
