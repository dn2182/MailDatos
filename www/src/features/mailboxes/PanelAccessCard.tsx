import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { updateAdminRole } from "@/api/admins";
import { listDomains } from "@/api/domains";
import type { Mailbox } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

const NONE = "__none__";
const SUPER = "__super__";

/**
 * Promote this mailbox's owner to a panel admin, or demote an admin back to a
 * regular user — the mailbox and all its mail survive either way. Rendered
 * only for super admins (the role route is super-only).
 */
export function PanelAccessCard({ mailbox }: { mailbox: Mailbox }) {
  const qc = useQueryClient();
  const current = !mailbox.is_admin
    ? NONE
    : (mailbox.admin_domain_id ?? SUPER);
  const [role, setRole] = useState(current);

  useEffect(() => {
    setRole(current);
  }, [current]);

  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  const realDomains = domains.data?.filter((d) => !d.alias_of) ?? [];

  const save = useMutation({
    mutationFn: () =>
      updateAdminRole(
        mailbox.id,
        role !== NONE,
        role === NONE || role === SUPER ? null : role,
      ),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["mailboxes"] });
      qc.invalidateQueries({ queryKey: ["admins"] });
      toast({
        title:
          role === NONE ? "Admin access removed" : "Panel access updated",
        variant: "success",
      });
    },
    onError: (err) =>
      toast({
        title: "Failed to change panel access",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Panel access</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="space-y-1">
          <Label htmlFor="mb-panel-access">Admin role</Label>
          <Select value={role} onValueChange={setRole}>
            <SelectTrigger id="mb-panel-access">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={NONE}>
                Regular user — mailbox only, no panel access
              </SelectItem>
              <SelectItem value={SUPER}>Super admin — all domains</SelectItem>
              {realDomains.map((d) => (
                <SelectItem key={d.id} value={d.id}>
                  Domain admin — {d.name} only
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <Button
          onClick={() => save.mutate()}
          disabled={save.isPending || role === current}
        >
          {save.isPending ? "Saving…" : "Update access"}
        </Button>
        <p className="text-xs text-fg-subtle">
          Changing this never touches the mailbox or its mail — it only grants
          or removes admin-panel rights. Demoting an admin signs them out of
          the panel; the last active super admin can&apos;t be demoted.
        </p>
      </CardContent>
    </Card>
  );
}
