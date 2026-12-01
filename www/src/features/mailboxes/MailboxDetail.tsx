import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  listMailboxes,
  updateMailbox,
  updateMailboxActive,
  updateMailboxPassword,
  updateMailboxQuota,
  type Mailbox,
} from "@/api/mailboxes";
import { listAliases } from "@/api/aliases";
import { ApiError } from "@/api/client";
import { PageHeader } from "@/components/layout/PageHeader";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { toast } from "@/lib/toast";
import { UsageBar } from "./UsageBar";
import { ActivityChart } from "./ActivityChart";
import { LimitsCard } from "./LimitsCard";
import { ForwardingCard } from "./ForwardingCard";
import { AutoreplyCard } from "./AutoreplyCard";
import { EmailAddressesCard } from "./EmailAddressesCard";
import { PanelAccessCard } from "./PanelAccessCard";
import { useAuth } from "@/hooks/useAuth";

function GeneralTab({ mailbox }: { mailbox: Mailbox }) {
  const { isSuperAdmin } = useAuth();
  const queryClient = useQueryClient();
  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ["mailboxes"] });

  const [password, setPassword] = useState("");
  const [quota, setQuota] = useState(String(mailbox.quota_gb));
  const [displayName, setDisplayName] = useState(mailbox.display_name ?? "");

  function errorToast(title: string, err: unknown) {
    toast({
      title,
      description: err instanceof ApiError ? err.message : undefined,
      variant: "danger",
    });
  }

  const changeName = useMutation({
    mutationFn: () =>
      updateMailbox(mailbox.id, { display_name: displayName.trim() }),
    onSuccess: () => {
      invalidate();
      toast({ title: "Display name updated", variant: "success" });
    },
    onError: (err) => errorToast("Failed to update display name", err),
  });

  const changePassword = useMutation({
    mutationFn: () => updateMailboxPassword(mailbox.id, password),
    onSuccess: () => {
      setPassword("");
      toast({ title: "Password updated", variant: "success" });
    },
    onError: (err) => errorToast("Failed to update password", err),
  });

  const changeQuota = useMutation({
    mutationFn: () => updateMailboxQuota(mailbox.id, Number(quota)),
    onSuccess: () => {
      invalidate();
      toast({ title: "Quota updated", variant: "success" });
    },
    onError: (err) => errorToast("Failed to update quota", err),
  });

  const toggleActive = useMutation({
    mutationFn: (value: boolean) => updateMailboxActive(mailbox.id, value),
    onSuccess: (_, value) => {
      invalidate();
      toast({
        title: value ? "Mailbox activated" : "Mailbox deactivated",
        variant: "success",
      });
    },
    onError: (err) => errorToast("Failed to update mailbox", err),
  });

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>Overview</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4 text-sm">
          {mailbox.domain_id && (
            <UsageBar usedGb={mailbox.used_gb} quotaGb={mailbox.quota_gb} />
          )}
          <div className="space-y-1">
            <Label htmlFor="mb-display-name">Display name</Label>
            <div className="flex items-center gap-2">
              <Input
                id="mb-display-name"
                placeholder="Jane Doe"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
              />
              <Button
                variant="outline"
                onClick={() => changeName.mutate()}
                disabled={
                  changeName.isPending ||
                  displayName.trim() === (mailbox.display_name ?? "")
                }
              >
                {changeName.isPending ? "Saving…" : "Save"}
              </Button>
            </div>
          </div>
          <dl className="grid grid-cols-2 gap-y-2">
            <dt className="text-fg-muted">Sent today</dt>
            <dd className="text-right">{mailbox.sent_today}</dd>
            <dt className="text-fg-muted">Received today</dt>
            <dd className="text-right">{mailbox.received_today}</dd>
            <dt className="text-fg-muted">Last login</dt>
            <dd className="text-right">
              <RelativeTime iso={mailbox.last_login_at} />
            </dd>
            <dt className="text-fg-muted">Created</dt>
            <dd className="text-right">
              <RelativeTime iso={mailbox.created_at} />
            </dd>
          </dl>
          <div className="flex items-center justify-between border-t border-line/20 pt-4">
            <Label htmlFor="mb-active">Active</Label>
            <Switch
              id="mb-active"
              checked={mailbox.is_active}
              onCheckedChange={(v) => toggleActive.mutate(v)}
              disabled={toggleActive.isPending}
            />
          </div>
        </CardContent>
      </Card>

      <div className="space-y-4">
        {mailbox.domain_id && (
        <Card>
          <CardHeader>
            <CardTitle>Storage quota</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="space-y-1">
              <Label htmlFor="mb-quota">Quota (GB, 0 = unlimited)</Label>
              <Input
                id="mb-quota"
                type="number"
                min={0}
                step="0.5"
                value={quota}
                onChange={(e) => setQuota(e.target.value)}
              />
            </div>
            <Button
              onClick={() => changeQuota.mutate()}
              disabled={changeQuota.isPending}
            >
              {changeQuota.isPending ? "Saving…" : "Update quota"}
            </Button>
          </CardContent>
        </Card>
        )}

        <Card>
          <CardHeader>
            <CardTitle>Change password</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="space-y-1">
              <Label htmlFor="mb-password">New password</Label>
              <Input
                id="mb-password"
                type="password"
                placeholder="min 10 chars"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </div>
            <div className="flex items-center gap-3">
              <Button
                onClick={() => changePassword.mutate()}
                disabled={changePassword.isPending || password.length < 10}
              >
                {changePassword.isPending ? "Saving…" : "Set password"}
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      {isSuperAdmin && <PanelAccessCard mailbox={mailbox} />}

      {mailbox.domain_id && (
        <div className="lg:col-span-2">
          <ActivityChart mailboxId={mailbox.id} />
        </div>
      )}
    </div>
  );
}

export default function MailboxDetail() {
  const { id = "" } = useParams();
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["mailboxes"],
    queryFn: () => listMailboxes(),
  });

  const mailbox = data?.find((m) => m.id === id);

  const aliasesQuery = useQuery({
    queryKey: ["aliases", "mailbox", id],
    queryFn: () => listAliases({ mailbox_id: id }),
    enabled: !!mailbox && !!mailbox.domain_id,
  });

  return (
    <>
      <PageHeader
        title={mailbox ? mailbox.email : "User"}
        description="Quotas, forwarding, addresses, panel access, and activity for this account."
        action={
          <Button variant="outline" asChild>
            <Link to="/mailboxes">Back</Link>
          </Button>
        }
      />

      {isLoading && <LoadingState />}
      {error && <ErrorState error={error} onRetry={() => refetch()} />}
      {data && !mailbox && (
        <EmptyState
          title="Mailbox not found"
          description="It may have been removed."
          action={
            <Button variant="outline" asChild>
              <Link to="/mailboxes">Back to mailboxes</Link>
            </Button>
          }
        />
      )}

      {mailbox && (
        <div className="space-y-4">
          <div className="flex items-center gap-2">
            {!mailbox.is_active && <Badge variant="danger">Inactive</Badge>}
            {mailbox.is_admin && <Badge variant="info">Admin account</Badge>}
          </div>
          {!mailbox.domain_id && (
            <p className="rounded-md border border-line/30 bg-fg/5 px-3 py-2 text-sm text-fg-muted">
              Panel-only account — its email domain isn&apos;t hosted here, so
              it has no mailbox yet. Host the domain and the mailbox activates
              automatically; until then only the settings below apply.
            </p>
          )}
          {mailbox.domain_id && (
            <EmailAddressesCard
              mailbox={mailbox}
              aliases={aliasesQuery.data}
              isLoading={aliasesQuery.isLoading}
              error={aliasesQuery.error}
            />
          )}
          {mailbox.domain_id ? (
            <Tabs defaultValue="general">
              <TabsList>
                <TabsTrigger value="general">General</TabsTrigger>
                <TabsTrigger value="limits">Limits</TabsTrigger>
                <TabsTrigger value="forwarding">Forwarding</TabsTrigger>
                <TabsTrigger value="autoreply">Auto-reply</TabsTrigger>
              </TabsList>
              <TabsContent value="general">
                <GeneralTab mailbox={mailbox} />
              </TabsContent>
              <TabsContent value="limits">
                <LimitsCard mailbox={mailbox} />
              </TabsContent>
              <TabsContent value="forwarding">
                <ForwardingCard mailbox={mailbox} />
              </TabsContent>
              <TabsContent value="autoreply">
                <AutoreplyCard mailboxId={mailbox.id} />
              </TabsContent>
            </Tabs>
          ) : (
            <GeneralTab mailbox={mailbox} />
          )}
        </div>
      )}
    </>
  );
}
