import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  checkDomainDns,
  deactivateDomain,
  deleteDomain,
  getDomain,
  getDomainRecords,
  listDomains,
  updateDomain,
  type DomainDetail as DomainDetailData,
} from "@/api/domains";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { listResendKeys } from "@/api/resendKeys";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { useAuth } from "@/hooks/useAuth";
import { PageHeader } from "@/components/layout/PageHeader";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { StatCard } from "@/components/shared/StatCard";
import { statusTone } from "@/lib/constants";
import { useConfirm } from "@/hooks/useConfirm";
import { DnsRecordRow } from "./DnsRecordRow";
import { DkimCard } from "./DkimCard";
import { DnsCheckBoard } from "./DnsCheckBoard";
import { AliasedByCard } from "./AliasedByCard";
import { DeleteDomainDialog } from "./DeleteDomainDialog";
import { TransportCard } from "./TransportCard";

const NONE = "__none__";

/**
 * The editable half of the Settings tab (super admins only — domain
 * lifecycle): alias target and active flag, the same settings the list
 * page's edit dialog used to own. Only changed fields are sent. The domain
 * name stays immutable — rename means delete + re-add.
 */
function DomainSettingsEditor({ domain }: { domain: DomainDetailData }) {
  const queryClient = useQueryClient();
  const [aliasOf, setAliasOf] = useState<string>(domain.alias_of ?? NONE);
  const [isActive, setIsActive] = useState(domain.is_active);

  useEffect(() => {
    setAliasOf(domain.alias_of ?? NONE);
    setIsActive(domain.is_active);
  }, [domain]);

  const domainsQuery = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  const targets =
    domainsQuery.data?.filter((d) => d.id !== domain.id && !d.alias_of) ?? [];

  const save = useMutation({
    mutationFn: () => {
      const input: { alias_of?: string | null; is_active?: boolean } = {};
      const nextAlias = aliasOf === NONE ? null : aliasOf;
      if (nextAlias !== (domain.alias_of ?? null)) input.alias_of = nextAlias;
      if (isActive !== domain.is_active) input.is_active = isActive;
      return updateDomain(domain.id, input);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["domain", domain.id] });
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      toast({ title: "Domain updated", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to update domain",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  const dirty =
    (aliasOf === NONE ? null : aliasOf) !== (domain.alias_of ?? null) ||
    isActive !== domain.is_active;

  return (
    <div className="space-y-4 border-b border-line/20 pb-4">
      <div className="space-y-1.5">
        <Label htmlFor="domain-alias-of">Alias of</Label>
        <Select value={aliasOf} onValueChange={setAliasOf}>
          <SelectTrigger id="domain-alias-of">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={NONE}>Not an alias (a real domain)</SelectItem>
            {targets.map((d) => (
              <SelectItem key={d.id} value={d.id}>
                {d.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <p className="text-xs text-fg-subtle">
          An alias makes every address on the target domain answer here too. A
          domain with its own mailboxes, aliases, or groups can&apos;t become
          an alias — remove those first. The domain name itself can&apos;t be
          changed.
        </p>
      </div>

      <div className="flex items-center justify-between">
        <div>
          <Label htmlFor="domain-active">Active</Label>
          <p className="text-xs text-fg-subtle">
            Inactive domains stop routing mail but keep their configuration.
          </p>
        </div>
        <Switch
          id="domain-active"
          checked={isActive}
          onCheckedChange={setIsActive}
        />
      </div>

      <Button onClick={() => save.mutate()} disabled={save.isPending || !dirty}>
        {save.isPending ? "Saving…" : "Save settings"}
      </Button>
    </div>
  );
}

export default function DomainDetail() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const { isSuperAdmin } = useAuth();

  const domainQuery = useQuery({
    queryKey: ["domain", id],
    queryFn: () => getDomain(id),
    enabled: !!id,
  });

  const recordsQuery = useQuery({
    queryKey: ["domain", id, "records"],
    queryFn: () => getDomainRecords(id),
    enabled: !!id,
  });

  // Mirrors the send-path resolution order (domain key, else the default
  // row) so this page's "can this domain send via Resend" hints match
  // reality without re-deriving the rule server-side.
  const resendKeysQuery = useQuery({
    queryKey: ["resend-keys"],
    queryFn: () => listResendKeys(),
    staleTime: 30_000,
  });
  const hasResendKey = !!resendKeysQuery.data?.some(
    // domain_id is `omitempty` on the wire, so a default-row key arrives
    // with the field absent (undefined), not explicit null.
    (k) => k.status === "active" && (!k.domain_id || k.domain_id === id),
  );

  const recheck = useMutation({
    mutationFn: () => checkDomainDns(id),
    onSuccess: (updated) => {
      queryClient.setQueryData(["domain", id], updated);
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      const hasRecords = !!updated.dns_results?.checks?.length;
      toast({
        title: "DNS check complete",
        description: updated.dns_ok
          ? "All records verified."
          : hasRecords
            ? "Some records still need attention."
            : "No records to verify yet.",
        variant: updated.dns_ok ? "success" : "default",
      });
    },
    onError: (err) => {
      toast({
        title: "DNS check failed",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      });
    },
  });

  const deactivate = useMutation({
    mutationFn: () => deactivateDomain(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      toast({ title: "Domain deactivated", variant: "success" });
      navigate("/domains");
    },
    onError: (err) => {
      toast({
        title: "Failed to deactivate domain",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      });
    },
  });

  const deleteMut = useMutation({
    mutationFn: () => deleteDomain(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      toast({ title: "Domain deleted", variant: "success" });
      navigate("/domains");
    },
    onError: (err) => {
      setDeleteOpen(false);
      toast({
        title: "Failed to delete domain",
        description:
          err instanceof ApiError
            ? err.message
            : "Something went wrong — try again.",
        variant: "danger",
      });
    },
  });

  async function onDeactivate() {
    const ok = await confirm({
      title: "Deactivate domain?",
      description:
        "The domain is deactivated (soft delete). Mailboxes on it will stop working.",
      confirmLabel: "Deactivate",
      destructive: true,
    });
    if (ok) deactivate.mutate();
  }

  const domain = domainQuery.data;
  const isAlias = !!domain?.alias_of;
  const hasDnsRecords = !!domain?.dns_results?.checks?.length;

  return (
    <>
      <PageHeader
        title={domain?.name ?? "Domain"}
        description={
          domain?.alias_of
            ? `Alias of ${domain.alias_of_name} — every address on that domain also answers here.`
            : "Real domain — publish DNS records, then verify below."
        }
        action={
          <Button variant="outline" asChild>
            <Link to="/domains">Back</Link>
          </Button>
        }
      />

      {domainQuery.isLoading && <LoadingState />}
      {domainQuery.error && (
        <ErrorState
          error={domainQuery.error}
          onRetry={() => domainQuery.refetch()}
        />
      )}

      {domain && (
        <div className="space-y-4">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={domain.dns_ok ? "success" : "warning"}>
              {domain.dns_ok ? "DNS OK" : "DNS action needed"}
            </Badge>
            {!isAlias && (
              <Badge variant={domain.transport === "direct" ? "info" : "default"}>
                transport: {domain.transport ?? "resend"}
              </Badge>
            )}
            <Badge variant={statusTone(domain.outbound_status)}>
              outbound: {domain.outbound_status}
            </Badge>
            <Badge variant={statusTone(domain.inbound_status)}>
              inbound: {domain.inbound_status}
            </Badge>
            {!domain.resend_domain_id &&
              domain.transport !== "direct" &&
              (hasResendKey ? (
                <Badge variant="warning">Not registered with Resend yet</Badge>
              ) : (
                <Badge variant="info">No Resend API key</Badge>
              ))}
            {domain.alias_of && (
              <Badge variant="info">Alias of {domain.alias_of_name}</Badge>
            )}
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <StatCard
              label="Mailboxes"
              value={domain.mailbox_count}
              hint="on this domain"
              to="/mailboxes"
            />
            <StatCard
              label="DNS last checked"
              value={<RelativeTime iso={domain.dns_last_checked_at} />}
              hint={
                domain.dns_ok
                  ? "All records verified"
                  : !domain.dns_last_checked_at
                    ? "Not checked yet"
                    : hasDnsRecords
                      ? "Action needed"
                      : "No records to verify yet"
              }
              tone={
                domain.dns_ok
                  ? "success"
                  : !domain.dns_last_checked_at || !hasDnsRecords
                    ? "default"
                    : "warning"
              }
            />
            <StatCard
              label="Resend registration"
              value={
                domain.resend_domain_id
                  ? "Registered"
                  : hasResendKey
                    ? "Not registered yet"
                    : "No API key"
              }
              hint={
                domain.resend_domain_id
                  ? domain.resend_domain_id
                  : hasResendKey
                    ? "Click Register with Resend below"
                    : "Add an API key under Keys"
              }
              tone={domain.resend_domain_id ? "success" : "warning"}
            />
          </div>
          {!domain.resend_domain_id &&
            domain.transport !== "direct" &&
            (hasResendKey ? (
              <div className="flex flex-wrap items-center gap-3 rounded-md border border-line/30 bg-fg/5 px-3 py-2.5">
                <Button
                  onClick={() => recheck.mutate()}
                  disabled={recheck.isPending}
                >
                  {recheck.isPending
                    ? "Registering…"
                    : "Register with Resend"}
                </Button>
                <p className="text-sm text-fg-muted">
                  An API key is configured. Registering creates this domain in
                  Resend and pulls its DNS records — happens automatically
                  within the hour too, this just does it now.
                </p>
              </div>
            ) : (
              <p className="text-sm text-fg-muted">
                No Resend API key yet?{" "}
                <Link to="/keys" className="text-brand-600 hover:underline">
                  Add it under Keys
                </Link>{" "}
                — then come back here and register this domain, no restart
                needed.
              </p>
            ))}

          <Tabs defaultValue="records">
            <TabsList>
              <TabsTrigger value="records">Records</TabsTrigger>
              <TabsTrigger value="dns">DNS Check</TabsTrigger>
              {!isAlias && (
                <TabsTrigger value="transport">Transport</TabsTrigger>
              )}
              {!isAlias && (
                <TabsTrigger value="aliased-by">Aliased by</TabsTrigger>
              )}
              <TabsTrigger value="settings">Settings</TabsTrigger>
            </TabsList>

            <TabsContent value="records">
              <Card>
                <CardHeader>
                  <CardTitle>Required DNS records</CardTitle>
                </CardHeader>
                <CardContent className="p-0">
                  {recordsQuery.isLoading && <LoadingState />}
                  {recordsQuery.error && (
                    <ErrorState
                      error={recordsQuery.error}
                      onRetry={() => recordsQuery.refetch()}
                    />
                  )}
                  {recordsQuery.data && recordsQuery.data.length === 0 && (
                    <EmptyState
                      title="No records available"
                      description="Resend-sourced records are empty until an API key is configured."
                    />
                  )}
                  {recordsQuery.data?.map((r, i) => (
                    <DnsRecordRow key={`${r.type}-${r.name}-${i}`} record={r} />
                  ))}
                </CardContent>
              </Card>

              {!isAlias && (
                <div className="mt-4">
                  <DkimCard
                    domainId={domain.id}
                    domainName={domain.name}
                    hasKey={
                      recordsQuery.data?.some((r) => r.record === "dkim") ??
                      false
                    }
                  />
                </div>
              )}
            </TabsContent>

            <TabsContent value="dns">
              <DnsCheckBoard
                results={domain.dns_results}
                resendConfigured={!!domain.resend_domain_id}
                onRecheck={() => recheck.mutate()}
                isChecking={recheck.isPending}
              />
            </TabsContent>

            {!isAlias && (
              <TabsContent value="transport">
                <TransportCard domain={domain} />
              </TabsContent>
            )}

            {!isAlias && (
              <TabsContent value="aliased-by">
                <AliasedByCard domainId={domain.id} domainName={domain.name} />
              </TabsContent>
            )}

            <TabsContent value="settings">
              <Card>
                <CardHeader>
                  <CardTitle>Settings</CardTitle>
                </CardHeader>
                <CardContent className="space-y-4 text-sm">
                  {isSuperAdmin && <DomainSettingsEditor domain={domain} />}
                  <dl className="grid grid-cols-2 gap-y-2">
                    {domain.alias_of && (
                      <>
                        <dt className="text-fg-muted">Alias of</dt>
                        <dd className="text-right">
                          <Link
                            to={`/domains/${domain.alias_of}`}
                            className="text-brand-600 hover:underline"
                          >
                            {domain.alias_of_name}
                          </Link>
                        </dd>
                      </>
                    )}
                    <dt className="text-fg-muted">Mailboxes</dt>
                    <dd className="text-right">{domain.mailbox_count}</dd>
                    <dt className="text-fg-muted">Resend domain ID</dt>
                    <dd className="text-right font-mono text-xs">
                      {domain.resend_domain_id ?? "—"}
                    </dd>
                    <dt className="text-fg-muted">DNS last checked</dt>
                    <dd className="text-right">
                      <RelativeTime iso={domain.dns_last_checked_at} />
                    </dd>
                    <dt className="text-fg-muted">Created</dt>
                    <dd className="text-right">
                      <RelativeTime iso={domain.created_at} />
                    </dd>
                  </dl>
                  <div className="border-t border-line/20 pt-4 space-y-4">
                    <div>
                      <Button
                        variant="destructive"
                        onClick={onDeactivate}
                        disabled={deactivate.isPending}
                      >
                        Deactivate domain
                      </Button>
                      <p className="mt-1 text-xs text-fg-muted">
                        Soft off — mailboxes and aliases stop routing, nothing
                        is deleted.
                      </p>
                    </div>
                    {isSuperAdmin && (
                      <div>
                        <Button
                          variant="destructive"
                          onClick={() => setDeleteOpen(true)}
                          disabled={deleteMut.isPending}
                        >
                          Delete domain
                        </Button>
                        <p className="mt-1 text-xs text-fg-muted">
                          Permanent. Refused while the domain still has
                          mailboxes, aliases, or groups.
                        </p>
                      </div>
                    )}
                  </div>
                </CardContent>
              </Card>
            </TabsContent>
          </Tabs>
        </div>
      )}
      {dialog}
      {domain && (
        <DeleteDomainDialog
          open={deleteOpen}
          domainName={domain.name}
          busy={deleteMut.isPending}
          onConfirm={() => deleteMut.mutate()}
          onCancel={() => setDeleteOpen(false)}
        />
      )}
    </>
  );
}
