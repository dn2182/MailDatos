import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  addGroupMember,
  getGroup,
  removeGroupMember,
  updateGroup,
} from "@/api/groups";
import { listMailboxes } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";

export function GroupDetailDialog({
  groupId,
  open,
  onOpenChange,
}: {
  groupId: string | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const [displayName, setDisplayName] = useState("");
  const [addMailboxId, setAddMailboxId] = useState("");

  const groupQuery = useQuery({
    queryKey: ["groups", groupId],
    queryFn: () => getGroup(groupId as string),
    enabled: open && !!groupId,
  });

  const mailboxesQuery = useQuery({
    queryKey: ["mailboxes"],
    queryFn: () => listMailboxes(),
    enabled: open,
  });

  useEffect(() => {
    if (groupQuery.data) setDisplayName(groupQuery.data.display_name);
  }, [groupQuery.data]);

  function invalidate() {
    queryClient.invalidateQueries({ queryKey: ["groups"] });
    if (groupId) {
      queryClient.invalidateQueries({ queryKey: ["groups", groupId] });
    }
  }

  function errorToast(title: string, err: unknown) {
    toast({
      title,
      description: err instanceof ApiError ? err.message : undefined,
      variant: "danger",
    });
  }

  const saveName = useMutation({
    mutationFn: () =>
      updateGroup(groupId as string, { display_name: displayName.trim() }),
    onSuccess: () => {
      invalidate();
      toast({ title: "Group updated", variant: "success" });
    },
    onError: (err) => errorToast("Failed to update group", err),
  });

  const toggleActive = useMutation({
    mutationFn: (value: boolean) =>
      updateGroup(groupId as string, { is_active: value }),
    onSuccess: () => {
      invalidate();
      toast({ title: "Group updated", variant: "success" });
    },
    onError: (err) => errorToast("Failed to update group", err),
  });

  const addMember = useMutation({
    mutationFn: () => addGroupMember(groupId as string, addMailboxId),
    onSuccess: () => {
      setAddMailboxId("");
      invalidate();
      toast({ title: "Member added", variant: "success" });
    },
    onError: (err) => errorToast("Failed to add member", err),
  });

  const removeMember = useMutation({
    mutationFn: (mailboxId: string) =>
      removeGroupMember(groupId as string, mailboxId),
    onSuccess: () => {
      invalidate();
      toast({ title: "Member removed", variant: "success" });
    },
    onError: (err) => errorToast("Failed to remove member", err),
  });

  const group = groupQuery.data;
  const memberIds = new Set(group?.members.map((m) => m.mailbox_id) ?? []);
  const availableMailboxes = (mailboxesQuery.data ?? []).filter(
    (m) => !memberIds.has(m.id),
  );
  const domainNameOf = (mailboxId: string) =>
    mailboxesQuery.data?.find((m) => m.id === mailboxId)?.domain_name;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {group ? `${group.local_part}@${group.domain_name}` : "Group"}
          </DialogTitle>
          <DialogDescription>
            Manage the distribution list's members and settings.
          </DialogDescription>
        </DialogHeader>

        {groupQuery.isLoading && <LoadingState />}
        {groupQuery.error && (
          <ErrorState
            error={groupQuery.error}
            onRetry={() => groupQuery.refetch()}
          />
        )}

        {group && (
          <div className="space-y-4">
            <div className="flex items-end gap-2">
              <div className="flex-1 space-y-1">
                <Label htmlFor="group-display-name-edit">Display name</Label>
                <Input
                  id="group-display-name-edit"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                />
              </div>
              <Button
                variant="outline"
                onClick={() => saveName.mutate()}
                disabled={
                  saveName.isPending || displayName === group.display_name
                }
              >
                {saveName.isPending ? "Saving…" : "Save"}
              </Button>
            </div>

            <div className="flex items-center justify-between border-t border-line/20 pt-4">
              <Label htmlFor="group-active">Active</Label>
              <Switch
                id="group-active"
                checked={group.is_active}
                onCheckedChange={(v) => toggleActive.mutate(v)}
                disabled={toggleActive.isPending}
              />
            </div>

            <div className="space-y-2 border-t border-line/20 pt-4">
              <div className="flex items-center justify-between">
                <Label>Members ({group.members.length})</Label>
              </div>
              {group.members.length === 0 && (
                <p className="text-xs text-fg-subtle">No members yet.</p>
              )}
              {group.members.length > 0 && (
                <ul className="divide-y divide-line/20 rounded-md border border-line/30">
                  {group.members.map((m) => (
                    <li
                      key={m.mailbox_id}
                      className="flex items-center justify-between px-3 py-2"
                    >
                      <span className="flex items-center gap-2 text-sm">
                        <span className="font-mono text-fg">
                          {m.local_part}
                          {domainNameOf(m.mailbox_id)
                            ? `@${domainNameOf(m.mailbox_id)}`
                            : ""}
                        </span>
                        {!m.is_active && <Badge variant="danger">inactive</Badge>}
                      </span>
                      <Button
                        variant="ghost"
                        className="h-7 px-2 text-xs text-red-600 dark:text-red-400"
                        onClick={() => removeMember.mutate(m.mailbox_id)}
                        disabled={removeMember.isPending}
                      >
                        Remove
                      </Button>
                    </li>
                  ))}
                </ul>
              )}

              <div className="flex items-center gap-2 pt-1">
                <Select value={addMailboxId} onValueChange={setAddMailboxId}>
                  <SelectTrigger className="flex-1">
                    <SelectValue placeholder="Add a mailbox…" />
                  </SelectTrigger>
                  <SelectContent>
                    {availableMailboxes.map((m) => (
                      <SelectItem key={m.id} value={m.id}>
                        {m.local_part}@{m.domain_name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  onClick={() => addMember.mutate()}
                  disabled={!addMailboxId || addMember.isPending}
                >
                  Add
                </Button>
              </div>
            </div>
          </div>
        )}

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Close
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
