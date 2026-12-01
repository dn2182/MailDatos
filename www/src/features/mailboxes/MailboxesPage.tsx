import { useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { listMailboxes, deleteMailbox, type Mailbox } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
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
import { ConfirmDeleteDialog } from "@/components/shared/ConfirmDeleteDialog";
import { toast } from "@/lib/toast";
import { UsageBar } from "./UsageBar";
import { MailboxForm } from "./MailboxForm";

export default function MailboxesPage() {
  const [formOpen, setFormOpen] = useState(false);
  const [deletingMailbox, setDeletingMailbox] = useState<Mailbox | null>(null);
  const qc = useQueryClient();
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["mailboxes"],
    queryFn: () => listMailboxes(),
  });

  const deleteMut = useMutation({
    mutationFn: () => deleteMailbox(deletingMailbox!.id),
    onSuccess: () => {
      toast({ title: "Mailbox deleted", variant: "success" });
      qc.invalidateQueries({ queryKey: ["mailboxes"] });
      setDeletingMailbox(null);
    },
    onError: (err) =>
      toast({
        title: "Failed to delete mailbox",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  function onNew() {
    setFormOpen(true);
  }

  return (
    <>
      <PageHeader
        title="Users & Mailboxes"
        description="Every account — mailboxes and admins — with quota, activity, and panel access managed from each user's page."
        action={<Button onClick={onNew}>New user</Button>}
      />
      <Card>
        <CardContent className="p-0">
          {isLoading && <TableSkeleton columns={4} />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && data.length === 0 && (
            <EmptyState
              title="No mailboxes yet"
              description="Create a mailbox on one of your domains."
              action={<Button onClick={onNew}>New mailbox</Button>}
            />
          )}
          {data && data.length > 0 && (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Address</TableHead>
                  <TableHead className="w-48">Usage</TableHead>
                  <TableHead className="text-right">Today (s/r)</TableHead>
                  <TableHead>Last login</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((m) => (
                  <TableRow key={m.id}>
                    <TableCell>
                      <Link
                        to={`/mailboxes/${m.id}`}
                        className="font-mono font-medium text-brand-600 hover:underline"
                      >
                        {m.email}
                      </Link>
                      {m.is_admin && (
                        <Badge variant="info" className="ml-2">
                          {m.admin_domain_name
                            ? `${m.admin_domain_name} admin`
                            : "super admin"}
                        </Badge>
                      )}
                      {!m.domain_id && (
                        <Badge variant="default" className="ml-2">
                          panel-only — domain not hosted
                        </Badge>
                      )}
                      {m.display_name && (
                        <p className="text-xs text-fg-subtle">
                          {m.display_name}
                        </p>
                      )}
                    </TableCell>
                    <TableCell>
                      {m.domain_id ? (
                        <UsageBar usedGb={m.used_gb} quotaGb={m.quota_gb} />
                      ) : (
                        <span className="text-fg-subtle">—</span>
                      )}
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                      {m.sent_today} / {m.received_today}
                    </TableCell>
                    <TableCell className="text-fg-muted">
                      <RelativeTime iso={m.last_login_at} />
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex justify-end gap-2">
                        <Button
                          variant="ghost"
                          className="h-7 px-2 text-xs"
                          asChild
                        >
                          <Link to={`/mailboxes/${m.id}`}>Edit</Link>
                        </Button>
                        <Button
                          variant="ghost"
                          className="h-7 px-2 text-xs text-red-600 hover:bg-red-500/10 dark:text-red-400"
                          onClick={() => setDeletingMailbox(m)}
                        >
                          Remove
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
      <MailboxForm open={formOpen} onOpenChange={setFormOpen} />

      <ConfirmDeleteDialog
        open={deletingMailbox !== null}
        title={
          deletingMailbox ? `Delete ${deletingMailbox.email}?` : "Delete user?"
        }
        description="This permanently deletes the account along with its stored mail, aliases, group memberships, and send history. It cannot be undone — deactivate the account instead if you only want to stop it routing. The last active super admin can't be deleted."
        confirmText={deletingMailbox?.email ?? ""}
        confirmLabel="Delete user"
        busy={deleteMut.isPending}
        onConfirm={() => deleteMut.mutate()}
        onCancel={() => setDeletingMailbox(null)}
      />
    </>
  );
}
