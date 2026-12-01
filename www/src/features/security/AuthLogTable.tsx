import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { listAuthLog } from "@/api/security";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { TableSkeleton } from "@/components/shared/TableSkeleton";
import { RelativeTime } from "@/components/shared/RelativeTime";

export function AuthLogTable() {
  const [ip, setIp] = useState("");
  const filter = ip.trim() || undefined;

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["auth-log", filter ?? ""],
    queryFn: () => listAuthLog(filter),
  });

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3">
        <Input
          value={ip}
          onChange={(e) => setIp(e.target.value)}
          placeholder="Filter by IP…"
          className="max-w-xs font-mono"
        />
      </div>

      <div className="glass overflow-hidden rounded-2xl">
        {isLoading && <TableSkeleton columns={5} />}
        {error && <ErrorState error={error} onRetry={() => refetch()} />}
        {data && data.length === 0 && (
          <EmptyState
            title="No auth attempts"
            description={
              filter
                ? `No attempts recorded from ${filter}.`
                : "No authentication attempts have been recorded yet."
            }
          />
        )}
        {data && data.length > 0 && (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>IP</TableHead>
                <TableHead>Protocol</TableHead>
                <TableHead>Username</TableHead>
                <TableHead>Result</TableHead>
                <TableHead>Attempted</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data.map((e) => (
                <TableRow key={e.id}>
                  <TableCell className="font-mono text-xs">{e.ip}</TableCell>
                  <TableCell>
                    <Badge variant="info">{e.protocol}</Badge>
                  </TableCell>
                  <TableCell className="max-w-[16rem] truncate">
                    {e.username}
                  </TableCell>
                  <TableCell>
                    <Badge variant={e.success ? "success" : "danger"}>
                      {e.success ? "success" : "fail"}
                    </Badge>
                  </TableCell>
                  <TableCell className="whitespace-nowrap text-fg-muted">
                    <RelativeTime iso={e.attempted_at} />
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </div>
    </div>
  );
}
