import { useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  getResendSettings,
  updateResendSettings,
  type ResendSettings,
} from "@/api/settings";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { PageHeader } from "@/components/layout/PageHeader";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";

function SourceBadge({
  configured,
  source,
}: {
  configured: boolean;
  source: "panel" | "env" | "";
}) {
  if (!configured) {
    return <Badge variant="warning">not configured</Badge>;
  }
  return (
    <span className="flex items-center gap-2">
      <Badge variant="success">configured</Badge>
      <Badge variant="default">
        {source === "panel" ? "set here" : "from install (.env)"}
      </Badge>
    </span>
  );
}

function ResendCard({ settings }: { settings: ResendSettings }) {
  const qc = useQueryClient();
  const [webhookSecret, setWebhookSecret] = useState("");

  const save = useMutation({
    mutationFn: (input: { webhook_secret?: string }) =>
      updateResendSettings(input),
    onSuccess: () => {
      setWebhookSecret("");
      qc.invalidateQueries({ queryKey: ["settings", "resend"] });
      toast({ title: "Resend settings updated", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to update Resend settings",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  const dirty = webhookSecret !== "";

  function onSave() {
    const input: { webhook_secret?: string } = {};
    if (webhookSecret !== "") input.webhook_secret = webhookSecret;
    save.mutate(input);
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Resend integration</CardTitle>
      </CardHeader>
      <CardContent className="space-y-5">
        <p className="text-sm text-fg-muted">
          Resend relays this server&apos;s outbound mail and delivers inbound
          via webhook — the default transport, no port-25 reputation needed.
          The API key itself is managed per domain on the{" "}
          <Link to="/keys" className="text-brand-600 hover:underline">
            Keys
          </Link>{" "}
          page (the &quot;All domains (default)&quot; row covers domains
          without their own key). Changes here apply immediately, no restart.
        </p>

        <div className="space-y-1.5">
          <div className="flex items-center justify-between">
            <Label htmlFor="resend-webhook-secret">Webhook signing secret</Label>
            <SourceBadge
              configured={settings.webhook_secret_configured}
              source={settings.webhook_secret_source}
            />
          </div>
          <div className="flex items-center gap-2">
            <Input
              id="resend-webhook-secret"
              type="password"
              placeholder={
                settings.webhook_secret_configured
                  ? "enter a new secret to replace the current one"
                  : "whsec_..."
              }
              value={webhookSecret}
              onChange={(e) => setWebhookSecret(e.target.value)}
            />
            {settings.webhook_secret_source === "panel" && (
              <Button
                variant="outline"
                onClick={() => save.mutate({ webhook_secret: "" })}
                disabled={save.isPending}
              >
                Clear
              </Button>
            )}
          </div>
          <p className="text-xs text-fg-subtle">
            From the Resend dashboard&apos;s webhook settings — verifies that
            delivery events really come from Resend. Without it, unsigned
            webhook payloads are accepted (dev only).
          </p>
        </div>

        <div className="flex items-center gap-3">
          <Button onClick={onSave} disabled={!dirty || save.isPending}>
            {save.isPending ? "Saving…" : "Save"}
          </Button>
          <p className="text-xs text-fg-subtle">
            A value saved here overrides the one from the installer&apos;s
            .env; Clear reverts to it.
          </p>
        </div>
      </CardContent>
    </Card>
  );
}

export default function SettingsPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["settings", "resend"],
    queryFn: getResendSettings,
  });

  return (
    <>
      <PageHeader
        title="Integrations"
        description="Server-wide integration credentials — editable live, applied without a restart."
      />
      {isLoading && <LoadingState />}
      {error && <ErrorState error={error} onRetry={() => refetch()} />}
      {data && <ResendCard settings={data} />}
    </>
  );
}
