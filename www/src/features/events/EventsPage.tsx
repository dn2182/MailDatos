import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { listEvents, type WebhookEvent } from "@/api/events";
import { PageHeader } from "@/components/layout/PageHeader";
import { Badge, type BadgeProps } from "@/components/ui/badge";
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
import { CopyField } from "@/components/shared/CopyField";
import { RelativeTime } from "@/components/shared/RelativeTime";

const ALL = "all";

/** Colour a Resend event type by the kind of outcome it represents. */
function eventTone(type: string): BadgeProps["variant"] {
  if (type.includes("bounced") || type.includes("complained")) return "danger";
  if (type.includes("delivered") || type.includes("sent")) return "success";
  if (type.includes("delayed") || type.includes("failed")) return "warning";
  if (type.includes("received")) return "info";
  return "default";
}

function ProcessedBadge({ event }: { event: WebhookEvent }) {
  if (event.error) return <Badge variant="danger">error</Badge>;
  if (event.processed) return <Badge variant="success">processed</Badge>;
  return <Badge variant="default">pending</Badge>;
}

export default function EventsPage() {
  const [type, setType] = useState<string>(ALL);

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["events"],
    queryFn: () => listEvents(100),
    // Events stream in from Resend webhooks — keep the ledger fresh.
    refetchInterval: 15_000,
  });

  // Distinct event types present in the current data, for the filter select.
  const types = useMemo(() => {
    const set = new Set((data ?? []).map((e) => e.event_type));
    return Array.from(set).sort();
  }, [data]);

  const filtered = useMemo(() => {
    if (!data) return data;
    return type === ALL ? data : data.filter((e) => e.event_type === type);
  }, [data, type]);

  return (
    <>
      <PageHeader
        title="Webhook events"
        description="Resend delivery events received by this server's webhook."
        action={
          <Select value={type} onValueChange={setType}>
            <SelectTrigger className="w-52">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL}>All event types</SelectItem>
              {types.map((t) => (
                <SelectItem key={t} value={t}>
                  {t}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        }
      />
      <Card>
        <CardContent className="p-0">
          {isLoading && <TableSkeleton columns={5} />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {filtered && filtered.length === 0 && (
            <EmptyState
              title="No events"
              description={
                type === ALL
                  ? "No webhook events have been received yet."
                  : `No "${type}" events in the recent ledger.`
              }
            />
          )}
          {filtered && filtered.length > 0 && (
            <TooltipProvider delayDuration={200}>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Event type</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Error</TableHead>
                    <TableHead>Event ID</TableHead>
                    <TableHead>Received</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filtered.map((e) => (
                    <TableRow key={e.id}>
                      <TableCell>
                        <Badge variant={eventTone(e.event_type)}>
                          {e.event_type}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <ProcessedBadge event={e} />
                      </TableCell>
                      <TableCell className="max-w-[20rem]">
                        {e.error ? (
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <span className="block cursor-help truncate text-xs text-red-600 dark:text-red-300">
                                {e.error}
                              </span>
                            </TooltipTrigger>
                            <TooltipContent className="max-w-sm break-words">
                              {e.error}
                            </TooltipContent>
                          </Tooltip>
                        ) : (
                          <span className="text-fg-subtle">—</span>
                        )}
                      </TableCell>
                      <TableCell className="w-[22rem]">
                        <CopyField value={e.event_id} />
                      </TableCell>
                      <TableCell className="whitespace-nowrap text-fg-muted">
                        <RelativeTime iso={e.received_at} />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TooltipProvider>
          )}
        </CardContent>
      </Card>
    </>
  );
}
