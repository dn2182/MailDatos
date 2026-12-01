import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { deleteGroup, listGroups, updateGroup, type Group } from "@/api/groups";
import { ApiError } from "@/api/client";
import { PageHeader } from "@/components/layout/PageHeader";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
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
import { useConfirm } from "@/hooks/useConfirm";
import { toast } from "@/lib/toast";
import { GroupForm } from "./GroupForm";
import { GroupDetailDialog } from "./GroupDetailDialog";

export default function GroupsPage() {
  const queryClient = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const [formOpen, setFormOpen] = useState(false);
  const [detailId, setDetailId] = useState<string | null>(null);

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["groups"],
    queryFn: () => listGroups(),
  });

  function errorToast(title: string, err: unknown) {
    toast({
      title,
      description: err instanceof ApiError ? err.message : undefined,
      variant: "danger",
    });
  }

  const toggleActive = useMutation({
    mutationFn: ({ id, value }: { id: string; value: boolean }) =>
      updateGroup(id, { is_active: value }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["groups"] }),
    onError: (err) => errorToast("Failed to update group", err),
  });

  const remove = useMutation({
    mutationFn: deleteGroup,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["groups"] });
      toast({ title: "Group deleted", variant: "success" });
    },
    onError: (err) => errorToast("Failed to delete group", err),
  });

  async function onDelete(g: Group) {
    const ok = await confirm({
      title: "Delete group?",
      description: `Remove ${g.local_part}@${g.domain_name} and its membership.`,
      confirmLabel: "Delete",
      destructive: true,
    });
    if (ok) remove.mutate(g.id);
  }

  return (
    <>
      <PageHeader
        title="Groups"
        description="Distribution lists that fan mail out to several mailboxes."
        action={<Button onClick={() => setFormOpen(true)}>New group</Button>}
      />
      <Card>
        <CardContent className="p-0">
          {isLoading && <TableSkeleton columns={4} />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && data.length === 0 && (
            <EmptyState
              title="No groups yet"
              description="Create a distribution list to fan mail out to several mailboxes."
              action={
                <Button onClick={() => setFormOpen(true)}>New group</Button>
              }
            />
          )}
          {data && data.length > 0 && (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Address</TableHead>
                  <TableHead>Display name</TableHead>
                  <TableHead className="text-right">Members</TableHead>
                  <TableHead>Active</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((g) => (
                  <TableRow key={g.id}>
                    <TableCell>
                      <button
                        className="font-mono font-medium text-brand-600 hover:underline"
                        onClick={() => setDetailId(g.id)}
                      >
                        {g.local_part}@{g.domain_name}
                      </button>
                      {!g.is_active && (
                        <Badge variant="danger" className="ml-2">
                          inactive
                        </Badge>
                      )}
                    </TableCell>
                    <TableCell>{g.display_name || "—"}</TableCell>
                    <TableCell className="text-right tabular-nums">
                      {g.member_count}
                    </TableCell>
                    <TableCell>
                      <Switch
                        checked={g.is_active}
                        onCheckedChange={(v) =>
                          toggleActive.mutate({ id: g.id, value: v })
                        }
                        disabled={toggleActive.isPending}
                      />
                    </TableCell>
                    <TableCell className="text-right">
                      <Button
                        variant="ghost"
                        className="h-7 px-2 text-xs"
                        onClick={() => setDetailId(g.id)}
                      >
                        Manage
                      </Button>
                      <Button
                        variant="ghost"
                        className="h-7 px-2 text-xs text-red-600 dark:text-red-400"
                        onClick={() => onDelete(g)}
                        disabled={remove.isPending}
                      >
                        Delete
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
      <GroupForm open={formOpen} onOpenChange={setFormOpen} />
      <GroupDetailDialog
        groupId={detailId}
        open={detailId !== null}
        onOpenChange={(open) => !open && setDetailId(null)}
      />
      {dialog}
    </>
  );
}
