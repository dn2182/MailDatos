import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { generateDkimKey, setDomainTransport, type DnsRecord } from "@/api/domains";
import { getServerReadiness, READINESS_QUERY_KEY } from "@/api/readiness";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { READINESS_CHECK_LABELS, statusTone } from "@/lib/constants";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { CopyField } from "@/components/shared/CopyField";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";

/** Guided resend → direct switch: preflight, DKIM key, DNS staging, verify, flip. */
export function TransportSwitchDialog({
  open,
  domainId,
  domainName,
  onClose,
}: {
  open: boolean;
  domainId: string;
  domainName: string;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [dkimRecord, setDkimRecord] = useState<DnsRecord | null>(null);
  const [force, setForce] = useState(false);

  const readinessQuery = useQuery({
    queryKey: READINESS_QUERY_KEY,
    queryFn: getServerReadiness,
    enabled: open,
  });

  const generateDkim = useMutation({
    mutationFn: () => generateDkimKey(domainId),
    onSuccess: (record) => {
      setDkimRecord(record);
      toast({
        title: "DKIM key generated",
        description: "Publish the TXT record below, then continue to the DNS records.",
        variant: "success",
      });
    },
    onError: (err) =>
      toast({
        title: "Failed to generate DKIM key",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  const flip = useMutation({
    mutationFn: () => setDomainTransport(domainId, "direct", force),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["domain", domainId] });
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      toast({
        title: "Switched to direct transport",
        description: `${domainName} now sends and receives through the server's own MTA.`,
        variant: "success",
      });
      close();
    },
    onError: (err) =>
      toast({
        title: "Switch failed",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  function close() {
    setDkimRecord(null);
    onClose();
  }

  const ready = readinessQuery.data?.ready ?? false;

  return (
    <Dialog open={open} onOpenChange={(o) => !o && close()}>
      <DialogContent className="max-h-[85vh] max-w-lg overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Switch {domainName} to direct transport</DialogTitle>
          <DialogDescription>
            Direct mode sends and receives mail through this server&apos;s own
            port-25 MTA instead of Resend — no per-message cost, no third
            party, but it needs real IP reputation and DNS in place first.
            Resend&apos;s registration is kept, so switching back later is a
            pure DNS operation.
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-5 text-sm">
          <section className="space-y-2">
            <p className="font-medium text-fg">1. Server readiness</p>
            {readinessQuery.isLoading && (
              <LoadingState label="Checking server readiness…" />
            )}
            {readinessQuery.error && (
              <ErrorState
                error={readinessQuery.error}
                onRetry={() => readinessQuery.refetch()}
              />
            )}
            {readinessQuery.data && (
              <>
                <div className="flex flex-wrap gap-1.5">
                  {readinessQuery.data.checks.map((check) => (
                    <Badge key={check.name} variant={statusTone(check.status)}>
                      {READINESS_CHECK_LABELS[check.name] ?? check.name}
                    </Badge>
                  ))}
                </div>
                <p className="text-xs text-fg-muted">
                  {ready
                    ? "The server meets every prerequisite for direct transport."
                    : "Not ready yet — see Security → Readiness for what each check needs and how to fix it. The switch stays disabled until every check but the blacklist courtesy check passes."}
                </p>
              </>
            )}
          </section>

          <section className="space-y-2">
            <p className="font-medium text-fg">2. DKIM signing key</p>
            <p className="text-xs text-fg-muted">
              Direct mode signs every outgoing message with its own DKIM key.
              Generating a new key rotates any existing one — the old record
              stays valid in DNS until you remove it.
            </p>
            <Button
              variant="outline"
              onClick={() => generateDkim.mutate()}
              disabled={generateDkim.isPending}
            >
              {generateDkim.isPending
                ? "Generating…"
                : dkimRecord
                  ? "Regenerate DKIM key"
                  : "Generate DKIM key"}
            </Button>
            {dkimRecord && (
              <div className="space-y-1 rounded-lg border border-line/20 p-3">
                <p className="text-xs uppercase tracking-wide text-fg-subtle">
                  {dkimRecord.type} · {dkimRecord.name}
                </p>
                <CopyField value={dkimRecord.value} />
              </div>
            )}
          </section>

          <section className="space-y-1">
            <p className="font-medium text-fg">
              3. Publish the direct-mode DNS records
            </p>
            <p className="text-xs text-fg-muted">
              Add the MX, SPF, and DMARC records for direct mode from this
              domain&apos;s Records tab, alongside the DKIM record above.
              Keep the existing Resend records in place until the switch is
              verified.
            </p>
          </section>

          <section className="space-y-1">
            <p className="font-medium text-fg">4. Verify</p>
            <p className="text-xs text-fg-muted">
              Run a check from the DNS Check tab once the records have
              propagated. MX may still show Resend during propagation — that
              passes as long as the server&apos;s MX is present in the answer.
            </p>
          </section>

          <p className="text-xs text-fg-subtle">
            Flipping below switches outbound immediately, including
            already-queued mail. The webhook endpoint stays live throughout,
            so inbound mail isn&apos;t lost while DNS propagates.
          </p>

          {!ready && (
            <label className="flex items-start gap-2 rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs text-fg">
              <input
                type="checkbox"
                className="mt-0.5"
                checked={force}
                onChange={(e) => setForce(e.target.checked)}
              />
              <span>
                Switch anyway, ignoring the failed readiness checks. External
                mail may be rejected or land in spam until they pass — a valid
                choice on a test box or while DNS/PTR is still propagating.
                The DKIM key is still required either way.
              </span>
            </label>
          )}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={close} disabled={flip.isPending}>
            Cancel
          </Button>
          <Button
            onClick={() => flip.mutate()}
            disabled={(!ready && !force) || flip.isPending}
          >
            {flip.isPending ? "Switching…" : "Switch to direct"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
