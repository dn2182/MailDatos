import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  deleteResendKey,
  listResendKeys,
  type ResendKey,
} from "@/api/resendKeys";
import { listDomains } from "@/api/domains";
import { ApiError } from "@/api/client";
import { useAuth } from "@/hooks/useAuth";
import { toast } from "@/lib/toast";
import { statusTone } from "@/lib/constants";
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
import { useConfirm } from "@/hooks/useConfirm";
import { ResendKeyForm } from "./ResendKeyForm";
import { ResendKeyRotateDialog } from "./ResendKeyRotateDialog";

export function ResendKeysPanel() {
  const queryClient = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const { adminScope } = useAuth();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<ResendKey | null>(null);
  const [rotating, setRotating] = useState<ResendKey | null>(null);

  // Domain admins are scoped server-side (no domain_id needed); a super
  // admin with no filter sees every domain's key plus the default row.
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["resend-keys"],
    queryFn: () => listResendKeys(),
  });

  const domains = useQuery({
    queryKey: ["domains"],
    queryFn: listDomains,
    enabled: !adminScope,
  });
  function domainLabel(domainId: string | null) {
    if (!domainId) return "All domains (default)";
    return domains.data?.find((d) => d.id === domainId)?.name ?? domainId;
  }

  const remove = useMutation({
    mutationFn: deleteResendKey,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["resend-keys"] });
      toast({ title: "Key removed", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to remove key",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  async function onRemove(key: ResendKey) {
    const ok = await confirm({
      title: "Remove Resend API key?",
      description: `${key.label} will stop being usable for sending.`,
      confirmLabel: "Remove",
      destructive: true,
    });
    if (ok) remove.mutate(key.id);
  }

  function openEdit(key: ResendKey) {
    setEditing(key);
    setFormOpen(true);
  }

  function openCreate() {
    setEditing(null);
    setFormOpen(true);
  }

  function openRotate(key: ResendKey) {
    setFormOpen(false);
    setRotating(key);
  }

  return (
    <>
      <Card>
        <CardContent className="p-0">
          <div className="flex items-center justify-between border-b border-line/20 p-4">
            <p className="text-sm text-fg-muted">
              {adminScope
                ? "The Resend API key used to send outbound mail for this domain. The key value is write-only once saved — it's never shown again."
                : "Keys used to send outbound mail through Resend. The key value is write-only once saved — it's never shown again."}
            </p>
            <Button onClick={openCreate}>New Resend key</Button>
          </div>
          {isLoading && <TableSkeleton columns={adminScope ? 3 : 4} />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && data.length === 0 && (
            <EmptyState
              title={
                adminScope
                  ? "No Resend key for this domain"
                  : "No Resend API keys yet"
              }
              description={
                adminScope
                  ? "Add one to send outbound mail."
                  : "Add a Resend API key to send mail through Resend for a domain."
              }
              action={<Button onClick={openCreate}>New Resend key</Button>}
            />
          )}
          {data && data.length > 0 && (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Label</TableHead>
                  {!adminScope && <TableHead>Domain scope</TableHead>}
                  <TableHead>Status</TableHead>
                  <TableHead />
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.map((k) => (
                  <TableRow key={k.id}>
                    <TableCell className="font-medium">{k.label}</TableCell>
                    {!adminScope && (
                      <TableCell className="text-fg-muted">
                        {domainLabel(k.domain_id)}
                      </TableCell>
                    )}
                    <TableCell>
                      <Badge variant={statusTone(k.status)}>{k.status}</Badge>
                    </TableCell>
                    <TableCell className="text-right">
                      {k.status === "active" && (
                        <Button
                          variant="ghost"
                          className="h-7 px-2 text-xs"
                          onClick={() => openRotate(k)}
                        >
                          Rotate
                        </Button>
                      )}
                      <Button
                        variant="ghost"
                        className="h-7 px-2 text-xs"
                        onClick={() => openEdit(k)}
                      >
                        Edit
                      </Button>
                      <Button
                        variant="ghost"
                        className="h-7 px-2 text-xs text-red-600 dark:text-red-400"
                        onClick={() => onRemove(k)}
                        disabled={remove.isPending}
                      >
                        Remove
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
      <ResendKeyForm
        open={formOpen}
        onOpenChange={setFormOpen}
        editing={editing}
        keys={data ?? []}
        onRotateInstead={openRotate}
      />
      <ResendKeyRotateDialog
        open={!!rotating}
        onOpenChange={(open) => {
          if (!open) setRotating(null);
        }}
        keyRow={rotating}
      />
      {dialog}
    </>
  );
}
