import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { deleteAlias, listAliases, type Alias } from "@/api/aliases";
import { ApiError } from "@/api/client";
import { PageHeader } from "@/components/layout/PageHeader";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { TableSkeleton } from "@/components/shared/TableSkeleton";
import { useConfirm } from "@/hooks/useConfirm";
import { toast } from "@/lib/toast";
import { AliasForm } from "./AliasForm";

interface AliasGroup {
  key: string;
  address: string;
  isCatchAll: boolean;
  rows: Alias[];
}

/**
 * Non-catch-all rows targeting a mailbox are addresses owned by that
 * mailbox — managed from MailboxDetail's edit modal, not here. This page
 * only manages catch-alls and external forwards; mailbox-owned rows show
 * as a link through to the owning mailbox.
 */
function isMailboxOwnedRow(a: Alias): boolean {
  return a.local_part !== "*" && !!a.target_mailbox_id;
}

function groupAliases(aliases: Alias[]): AliasGroup[] {
  const map = new Map<string, AliasGroup>();
  for (const a of aliases) {
    const key = `${a.domain_id}|${a.local_part}`;
    let group = map.get(key);
    if (!group) {
      group = {
        key,
        address: `${a.local_part}@${a.domain_name}`,
        isCatchAll: a.local_part === "*",
        rows: [],
      };
      map.set(key, group);
    }
    group.rows.push(a);
  }
  return Array.from(map.values())
    .filter((group) => group.rows.some((a) => !isMailboxOwnedRow(a)))
    .sort((x, y) => x.address.localeCompare(y.address));
}

function targetLabel(a: Alias): string {
  if (a.target_mailbox) return a.target_mailbox;
  if (a.target_external) return a.target_external;
  return "—";
}

export default function AliasesPage() {
  const queryClient = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const [formOpen, setFormOpen] = useState(false);

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["aliases"],
    queryFn: () => listAliases(),
  });

  const remove = useMutation({
    mutationFn: deleteAlias,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["aliases"] });
      toast({ title: "Alias target removed", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to remove alias target",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  const groups = useMemo(() => groupAliases(data ?? []), [data]);

  async function onRemove(a: Alias) {
    const ok = await confirm({
      title: "Delete alias target?",
      description: `Remove ${targetLabel(a)} from ${a.local_part}@${a.domain_name}.`,
      confirmLabel: "Delete",
      destructive: true,
    });
    if (ok) remove.mutate(a.id);
  }

  return (
    <>
      <PageHeader
        title="Forwarding & catch-all"
        description="Catch-all rules and external forwards not owned by a mailbox."
        action={<Button onClick={() => setFormOpen(true)}>New forward</Button>}
      />

      {isLoading && (
        <Card>
          <CardContent className="p-0">
            <TableSkeleton rows={4} columns={2} />
          </CardContent>
        </Card>
      )}
      {error && <ErrorState error={error} onRetry={() => refetch()} />}
      {data && groups.length === 0 && (
        <Card>
          <CardContent className="p-0">
            <EmptyState
              title="No catch-alls or external forwards yet"
              description="A mailbox's own addresses are managed from its detail page. Add a catch-all or a forward to an external email here."
              action={
                <Button onClick={() => setFormOpen(true)}>New forward</Button>
              }
            />
          </CardContent>
        </Card>
      )}

      {groups.length > 0 && (
        <div className="space-y-4">
          {groups.map((group) => (
            <Card key={group.key}>
              <CardHeader className="flex flex-row items-center gap-2">
                <CardTitle className="font-mono">{group.address}</CardTitle>
                {group.isCatchAll && <Badge variant="info">catch-all</Badge>}
                <span className="ml-auto text-xs text-fg-subtle">
                  {group.rows.length} target
                  {group.rows.length === 1 ? "" : "s"}
                </span>
              </CardHeader>
              <CardContent className="p-0">
                <ul className="divide-y divide-line/20">
                  {group.rows.map((a) =>
                    isMailboxOwnedRow(a) ? (
                      <li
                        key={a.id}
                        className="flex items-center justify-between px-4 py-2"
                      >
                        <span className="flex items-center gap-2 text-sm">
                          <Badge variant="default">mailbox</Badge>
                          <span className="text-fg-muted">
                            Managed on {targetLabel(a)}
                          </span>
                        </span>
                        {a.target_mailbox_id && (
                          <Link
                            to={`/mailboxes/${a.target_mailbox_id}`}
                            className="text-xs text-brand-600 hover:underline"
                          >
                            View mailbox
                          </Link>
                        )}
                      </li>
                    ) : (
                      <li
                        key={a.id}
                        className="flex items-center justify-between px-4 py-2"
                      >
                        <span className="flex items-center gap-2 text-sm">
                          <Badge
                            variant={a.target_mailbox ? "default" : "info"}
                          >
                            {a.target_mailbox ? "mailbox" : "external"}
                          </Badge>
                          <span className="text-fg">{targetLabel(a)}</span>
                          {!a.is_active && (
                            <Badge variant="danger">inactive</Badge>
                          )}
                        </span>
                        <Button
                          variant="ghost"
                          className="h-7 px-2 text-xs text-red-600 dark:text-red-400"
                          onClick={() => onRemove(a)}
                          disabled={remove.isPending}
                        >
                          Delete
                        </Button>
                      </li>
                    ),
                  )}
                </ul>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      <AliasForm open={formOpen} onOpenChange={setFormOpen} />
      {dialog}
    </>
  );
}
