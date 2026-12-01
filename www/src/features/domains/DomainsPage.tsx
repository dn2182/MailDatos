import { useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { listDomains, deleteDomain, type Domain } from "@/api/domains";
import { useAuth } from "@/hooks/useAuth";
import { PageHeader } from "@/components/layout/PageHeader";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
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
import { statusTone } from "@/lib/constants";
import { toast } from "@/lib/toast";
import { ApiError } from "@/api/client";
import { DomainForm } from "./DomainForm";
import { DeleteDomainDialog } from "./DeleteDomainDialog";

export default function DomainsPage() {
  const [formOpen, setFormOpen] = useState(false);
  const [deleting, setDeleting] = useState<Domain | null>(null);
  const { isSuperAdmin } = useAuth();
  const qc = useQueryClient();
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["domains"],
    queryFn: listDomains,
  });

  const deleteMut = useMutation({
    mutationFn: () => deleteDomain(deleting!.id),
    onSuccess: () => {
      toast({ title: "Domain deleted", variant: "success" });
      qc.invalidateQueries({ queryKey: ["domains"] });
      setDeleting(null);
    },
    onError: (err) =>
      toast({
        title: "Failed to delete domain",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  return (
    <>
      <PageHeader
        title="Domains"
        description="Manage domains, DNS verification, and Resend registration."
        action={
          isSuperAdmin ? (
            <Button onClick={() => setFormOpen(true)}>Add domain</Button>
          ) : undefined
        }
      />
      <Card>
        <CardContent className="p-0">
          {isLoading && <TableSkeleton columns={7} />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && data.length === 0 && (
            <EmptyState
              title="No domains yet"
              description="Add a domain to start configuring DNS and mailboxes."
              action={
                <Button onClick={() => setFormOpen(true)}>Add domain</Button>
              }
            />
          )}
          {data && data.length > 0 && (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Domain</TableHead>
                  <TableHead>DNS</TableHead>
                  <TableHead>Outbound</TableHead>
                  <TableHead>Inbound</TableHead>
                  <TableHead>DNS checked</TableHead>
                  <TableHead className="text-right">Mailboxes</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((d) => (
                  <TableRow key={d.id}>
                    <TableCell>
                      <Link
                        to={`/domains/${d.id}`}
                        className="font-mono font-medium text-brand-600 hover:underline"
                      >
                        {d.name}
                      </Link>
                      {d.alias_of && (
                        <Badge variant="info" className="ml-2">
                          → {d.alias_of_name}
                        </Badge>
                      )}
                      {!d.is_active && (
                        <Badge variant="default" className="ml-2">
                          inactive
                        </Badge>
                      )}
                    </TableCell>
                    <TableCell>
                      {d.dns_ok ? (
                        <Badge variant="success">OK</Badge>
                      ) : (
                        <Link
                          to={`/domains/${d.id}`}
                          title="Open the domain's Records tab to fix DNS"
                        >
                          <Badge
                            variant="warning"
                            className="cursor-pointer hover:underline"
                          >
                            Action needed
                          </Badge>
                        </Link>
                      )}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusTone(d.outbound_status)}>
                        {d.outbound_status}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusTone(d.inbound_status)}>
                        {d.inbound_status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-fg-muted">
                      <RelativeTime iso={d.dns_last_checked_at} />
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                      {d.mailbox_count}
                    </TableCell>
                    <TableCell className="text-right">
                      {isSuperAdmin && (
                        <div className="flex justify-end gap-2">
                          <Button
                            variant="ghost"
                            className="h-8 px-2 text-xs"
                            asChild
                          >
                            <Link to={`/domains/${d.id}`}>Edit</Link>
                          </Button>
                          <Button
                            variant="ghost"
                            className="h-8 px-2 text-xs text-red-600 hover:bg-red-500/10 dark:text-red-400"
                            onClick={() => setDeleting(d)}
                          >
                            Remove
                          </Button>
                        </div>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <DomainForm open={formOpen} onOpenChange={setFormOpen} />

      <DeleteDomainDialog
        open={deleting !== null}
        domainName={deleting?.name ?? ""}
        busy={deleteMut.isPending}
        onConfirm={() => deleteMut.mutate()}
        onCancel={() => setDeleting(null)}
      />
    </>
  );
}
