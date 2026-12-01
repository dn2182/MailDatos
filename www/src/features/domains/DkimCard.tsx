import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { generateDkimKey, type DnsRecord } from "@/api/domains";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { DnsRecordRow } from "./DnsRecordRow";

/**
 * DKIM signing key management, available on the Records tab in any transport
 * mode — generating it early is harmless and makes a later switch to direct
 * transport a one-click affair instead of a buried prerequisite.
 *
 * `hasKey` reflects whether the domain's records already include a dkim entry.
 */
export function DkimCard({
  domainId,
  domainName,
  hasKey,
}: {
  domainId: string;
  domainName: string;
  hasKey: boolean;
}) {
  const queryClient = useQueryClient();
  const [record, setRecord] = useState<DnsRecord | null>(null);

  const generate = useMutation({
    mutationFn: () => generateDkimKey(domainId),
    onSuccess: (r) => {
      setRecord(r);
      queryClient.invalidateQueries({ queryKey: ["domain", domainId] });
      queryClient.invalidateQueries({ queryKey: ["domain", domainId, "records"] });
      toast({
        title: hasKey ? "DKIM key rotated" : "DKIM key generated",
        description: "Publish the TXT record below at your DNS provider.",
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

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <CardTitle>DKIM signing key</CardTitle>
        <Button
          variant={hasKey ? "outline" : "default"}
          onClick={() => generate.mutate()}
          disabled={generate.isPending}
        >
          {generate.isPending
            ? "Generating…"
            : hasKey
              ? "Rotate key"
              : "Generate DKIM key"}
        </Button>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-sm text-fg-muted">
          {hasKey
            ? `${domainName} has an active DKIM key — its TXT record is listed above. Rotating issues a new key; the old record stays valid in DNS until you remove it.`
            : `Generate a key to sign mail from ${domainName} with this server's own signature. Required before switching to direct transport, and safe to create now — publishing its TXT record does no harm while you stay on Resend.`}
        </p>
        {record && (
          <div className="rounded-md border border-line/30">
            <DnsRecordRow record={record} />
          </div>
        )}
      </CardContent>
    </Card>
  );
}
