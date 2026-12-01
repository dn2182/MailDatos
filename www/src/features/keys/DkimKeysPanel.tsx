import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  deleteDkimKey,
  listDkimKeys,
  rotateDkimKey,
  updateDkimKey,
  type DkimKey,
} from "@/api/dkimKeys";
import { listDomains } from "@/api/domains";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { statusTone } from "@/lib/constants";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent } from "@/components/ui/card";
import { CopyField } from "@/components/shared/CopyField";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { LoadingState } from "@/components/shared/LoadingState";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { useConfirm } from "@/hooks/useConfirm";
import RefreshIcon from "@/components/icons/refresh-icon";
import { DkimKeyForm } from "./DkimKeyForm";

export function DkimKeysPanel() {
  const queryClient = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const [formOpen, setFormOpen] = useState(false);

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["dkim-keys"],
    queryFn: listDkimKeys,
  });

  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  function domainName(key: DkimKey): string {
    return domains.data?.find((d) => d.id === key.domain_id)?.name ?? key.domain_id;
  }
  function recordName(key: DkimKey): string {
    return `${key.selector}._domainkey.${domainName(key)}`;
  }

  function errorToast(title: string, err: unknown) {
    toast({
      title,
      description: err instanceof ApiError ? err.message : undefined,
      variant: "danger",
    });
  }

  function invalidate() {
    queryClient.invalidateQueries({ queryKey: ["dkim-keys"] });
  }

  const toggleActive = useMutation({
    mutationFn: ({ id, status }: { id: string; status: "active" | "inactive" }) =>
      updateDkimKey(id, { status }),
    onSuccess: () => {
      invalidate();
      toast({ title: "DKIM key updated", variant: "success" });
    },
    onError: (err) => errorToast("Failed to update DKIM key", err),
  });

  const rotate = useMutation({
    mutationFn: rotateDkimKey,
    onSuccess: () => {
      invalidate();
      toast({
        title: "DKIM key rotated",
        description:
          "Publish the new TXT record — the old one stays valid until you remove it.",
        variant: "success",
      });
    },
    onError: (err) => errorToast("Failed to rotate DKIM key", err),
  });

  const remove = useMutation({
    mutationFn: deleteDkimKey,
    onSuccess: () => {
      invalidate();
      toast({ title: "DKIM key removed", variant: "success" });
    },
    onError: (err) => errorToast("Failed to remove DKIM key", err),
  });

  async function onRotate(key: DkimKey) {
    const ok = await confirm({
      title: `Rotate DKIM key for ${domainName(key)}?`,
      description:
        "Generates a new signing key and TXT record. The old record stays valid in DNS until you remove it.",
      confirmLabel: "Rotate",
    });
    if (ok) rotate.mutate(key.id);
  }

  async function onRemove(key: DkimKey) {
    const ok = await confirm({
      title: "Remove DKIM key?",
      description: `${recordName(key)} will stop verifying signed mail once removed from DNS.`,
      confirmLabel: "Remove",
      destructive: true,
    });
    if (ok) remove.mutate(key.id);
  }

  return (
    <>
      <Card>
        <CardContent className="p-0">
          <div className="flex items-center justify-between border-b border-line/20 p-4">
            <p className="text-sm text-fg-muted">
              Signing keys for direct-transport domains.
            </p>
            <Button onClick={() => setFormOpen(true)}>New DKIM key</Button>
          </div>
          {isLoading && <LoadingState />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && data.length === 0 && (
            <EmptyState
              title="No DKIM keys yet"
              description="Generate a DKIM key for a domain to sign outgoing mail in direct transport."
              action={<Button onClick={() => setFormOpen(true)}>New DKIM key</Button>}
            />
          )}
          {data && data.length > 0 && (
            <ul className="divide-y divide-line/20">
              {data.map((key) => (
                <li key={key.id} className="space-y-3 p-4">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-sm font-medium text-fg">
                      {domainName(key)}
                    </span>
                    <Badge variant="info">{key.selector}</Badge>
                    <Badge>{key.algorithm}</Badge>
                    <Badge variant={statusTone(key.status)}>{key.status}</Badge>
                    <Switch
                      className="ml-auto"
                      checked={key.is_active}
                      onCheckedChange={(v) =>
                        toggleActive.mutate({
                          id: key.id,
                          status: v ? "active" : "inactive",
                        })
                      }
                      disabled={toggleActive.isPending || key.status === "revoked"}
                    />
                  </div>
                  <div className="grid gap-2 sm:grid-cols-2">
                    <div>
                      <p className="mb-1 text-xs uppercase tracking-wide text-fg-subtle">
                        TXT name
                      </p>
                      <CopyField value={recordName(key)} />
                    </div>
                    <div>
                      <p className="mb-1 text-xs uppercase tracking-wide text-fg-subtle">
                        TXT value
                      </p>
                      <CopyField value={key.public_txt} />
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button
                      variant="outline"
                      className="h-7 gap-1.5 px-2 text-xs"
                      onClick={() => onRotate(key)}
                      disabled={rotate.isPending}
                    >
                      <RefreshIcon size={14} />
                      Rotate
                    </Button>
                    <Button
                      variant="ghost"
                      className="h-7 px-2 text-xs text-red-600 dark:text-red-400"
                      onClick={() => onRemove(key)}
                      disabled={remove.isPending}
                    >
                      Remove
                    </Button>
                    <span className="ml-auto text-xs text-fg-subtle">
                      Created <RelativeTime iso={key.created_at} />
                    </span>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
      <DkimKeyForm open={formOpen} onOpenChange={setFormOpen} />
      {dialog}
    </>
  );
}
