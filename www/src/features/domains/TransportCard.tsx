import { useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { setDomainTransport, type DomainDetail } from "@/api/domains";
import { getServerReadiness, READINESS_QUERY_KEY } from "@/api/readiness";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { READINESS_CHECK_LABELS, statusTone } from "@/lib/constants";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { useConfirm } from "@/hooks/useConfirm";
import { TransportSwitchDialog } from "./TransportSwitchDialog";

/** Per-domain transport switch — hidden on alias domains, which always follow their target's mode. */
export function TransportCard({ domain }: { domain: DomainDetail }) {
  const queryClient = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const [switchDialogOpen, setSwitchDialogOpen] = useState(false);

  const transport = domain.transport ?? "resend";
  const isDirect = transport === "direct";

  const readinessQuery = useQuery({
    queryKey: READINESS_QUERY_KEY,
    queryFn: getServerReadiness,
    staleTime: 30_000,
  });

  const revert = useMutation({
    mutationFn: () => setDomainTransport(domain.id, "resend"),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["domain", domain.id] });
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      toast({
        title: "Switched to Resend",
        description: `${domain.name} sends and receives through Resend again.`,
        variant: "success",
      });
    },
    onError: (err) =>
      toast({
        title: "Switch failed",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  async function onToggle(next: boolean) {
    if (next) {
      setSwitchDialogOpen(true);
      return;
    }
    const ok = await confirm({
      title: `Switch ${domain.name} back to Resend?`,
      description:
        "Outbound reverts to Resend immediately. Port 25 keeps accepting inbound mail for this domain throughout, so nothing is lost while you restore Resend's DNS records.",
      confirmLabel: "Switch to Resend",
    });
    if (ok) revert.mutate();
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Transport</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <Label htmlFor="transport-toggle">
              {isDirect ? "Direct" : "Resend"}
            </Label>
            <p className="mt-1 text-xs text-fg-muted">
              {isDirect
                ? "Sending and receiving through this server's own port-25 MTA."
                : "Sending and receiving through Resend — the recommended default."}
            </p>
          </div>
          <Switch
            id="transport-toggle"
            checked={isDirect}
            onCheckedChange={onToggle}
            disabled={revert.isPending}
          />
        </div>

        <div className="border-t border-line/20 pt-3">
          <p className="mb-2 text-xs uppercase tracking-wide text-fg-subtle">
            Server readiness for direct transport
          </p>
          {readinessQuery.data ? (
            <div className="flex flex-wrap items-center gap-1.5">
              {readinessQuery.data.checks.map((check) => (
                <Badge key={check.name} variant={statusTone(check.status)}>
                  {READINESS_CHECK_LABELS[check.name] ?? check.name}
                </Badge>
              ))}
            </div>
          ) : (
            <p className="text-xs text-fg-muted">
              {readinessQuery.isError
                ? "Couldn't load readiness."
                : "Checking…"}
            </p>
          )}
          <Button variant="outline" className="mt-2 h-7 px-2 text-xs" asChild>
            <Link to="/security">See full readiness detail</Link>
          </Button>
        </div>
      </CardContent>

      <TransportSwitchDialog
        open={switchDialogOpen}
        domainId={domain.id}
        domainName={domain.name}
        onClose={() => setSwitchDialogOpen(false)}
      />
      {dialog}
    </Card>
  );
}
