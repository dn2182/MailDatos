import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { listAuditLog, type AuditLogEntry } from "@/api/security";
import { Badge, type BadgeProps } from "@/components/ui/badge";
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

const ALL = "all";

// Entities actually passed to h.audit(...) across the handlers package —
// the endpoint only filters by exact match, so we don't invent values.
const ENTITIES = [
  "admin",
  "alias",
  "domain",
  "domain_alias",
  "ip_ban",
  "mailbox",
  "outbound_message",
] as const;

function actionTone(action: string): BadgeProps["variant"] {
  if (action === "create") return "success";
  if (action === "delete" || action === "deactivate" || action === "lift") {
    return "danger";
  }
  return "info";
}

function adminLabel(row: AuditLogEntry): string {
  if (row.admin_email) return row.admin_email;
  if (row.admin_user_id) return row.admin_user_id.slice(0, 8);
  return "system";
}

function DetailsCell({ details }: { details: unknown }) {
  const pretty = useMemo(() => {
    try {
      return JSON.stringify(details, null, 2);
    } catch {
      return String(details);
    }
  }, [details]);

  const isEmpty =
    details == null ||
    (typeof details === "object" && Object.keys(details).length === 0);

  if (isEmpty) return <span className="text-fg-subtle">—</span>;

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="block max-w-[18rem] cursor-help truncate font-mono text-xs text-fg-muted">
          {pretty.replace(/\s+/g, " ")}
        </span>
      </TooltipTrigger>
      <TooltipContent className="max-w-sm whitespace-pre-wrap break-words font-mono text-[11px]">
        {pretty}
      </TooltipContent>
    </Tooltip>
  );
}

export function AuditLogTable() {
  const [entity, setEntity] = useState<string>(ALL);
  const filter = entity === ALL ? undefined : entity;

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["audit-log", filter ?? ""],
    queryFn: () => listAuditLog(filter),
  });

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <Select value={entity} onValueChange={setEntity}>
          <SelectTrigger className="w-52">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>All entities</SelectItem>
            {ENTITIES.map((e) => (
              <SelectItem key={e} value={e}>
                {e}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="glass overflow-hidden rounded-2xl">
        {isLoading && <TableSkeleton columns={5} />}
        {error && <ErrorState error={error} onRetry={() => refetch()} />}
        {data && data.length === 0 && (
          <EmptyState
            title="No audit entries"
            description={
              filter
                ? `No admin mutations recorded for "${filter}" yet.`
                : "No admin mutations have been recorded yet."
            }
          />
        )}
        {data && data.length > 0 && (
          <TooltipProvider delayDuration={200}>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Time</TableHead>
                  <TableHead>Admin</TableHead>
                  <TableHead>Action</TableHead>
                  <TableHead>Entity ID</TableHead>
                  <TableHead>Details</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((row) => (
                  <TableRow key={row.id}>
                    <TableCell className="whitespace-nowrap text-fg-muted">
                      <RelativeTime iso={row.created_at} />
                    </TableCell>
                    <TableCell
                      className="max-w-[12rem] truncate font-mono text-xs"
                      title={row.admin_user_id ?? undefined}
                    >
                      {adminLabel(row)}
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap items-center gap-1.5">
                        <Badge variant={actionTone(row.action)}>
                          {row.action}
                        </Badge>
                        <Badge variant="default">{row.entity}</Badge>
                      </div>
                    </TableCell>
                    <TableCell className="max-w-[10rem] truncate font-mono text-xs text-fg-muted">
                      {row.entity_id ?? "—"}
                    </TableCell>
                    <TableCell>
                      <DetailsCell details={row.details} />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TooltipProvider>
        )}
      </div>
    </div>
  );
}
