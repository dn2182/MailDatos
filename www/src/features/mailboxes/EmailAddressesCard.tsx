import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createAlias, deleteAlias, type Alias } from "@/api/aliases";
import { listDomains } from "@/api/domains";
import type { Mailbox } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";

/**
 * Lists every address that reaches this mailbox and manages the extra ones
 * inline — add a local part + domain, or remove an alias, right on the card.
 * The primary address is the mailbox identity and can't be removed.
 */
export function EmailAddressesCard({
  mailbox,
  aliases,
  isLoading,
  error,
}: {
  mailbox: Mailbox;
  aliases: Alias[] | undefined;
  isLoading: boolean;
  error: unknown;
}) {
  const qc = useQueryClient();
  const [localPart, setLocalPart] = useState("");
  const [domainId, setDomainId] = useState("");

  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  const realDomains = domains.data?.filter((d) => !d.alias_of) ?? [];

  const invalidate = () =>
    qc.invalidateQueries({ queryKey: ["aliases", "mailbox", mailbox.id] });

  const addMut = useMutation({
    mutationFn: () =>
      createAlias({
        domain_id: domainId,
        local_part: localPart.trim(),
        target_mailbox_id: mailbox.id,
      }),
    onSuccess: () => {
      setLocalPart("");
      invalidate();
      toast({ title: "Address added", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to add address",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  const removeMut = useMutation({
    mutationFn: (id: string) => deleteAlias(id),
    onSuccess: () => {
      invalidate();
      toast({ title: "Address removed", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to remove address",
        description:
          err instanceof ApiError ? err.message : "Something went wrong.",
        variant: "danger",
      }),
  });

  const canAdd =
    localPart.trim().length > 0 && domainId !== "" && !addMut.isPending;

  return (
    <Card>
      <CardHeader>
        <CardTitle>Email addresses</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {isLoading && <LoadingState />}
        {error ? <ErrorState error={error} /> : null}
        {!isLoading && !error && (
          <ul className="divide-y divide-line/20 rounded-md border border-line/30">
            <li className="flex items-center justify-between px-3 py-2">
              <span className="font-mono text-sm text-fg">
                {mailbox.local_part}@{mailbox.domain_name}
              </span>
              <Badge variant="info">primary</Badge>
            </li>
            {aliases?.map((a) => (
              <li
                key={a.id}
                className="flex items-center justify-between px-3 py-2"
              >
                <span className="font-mono text-sm text-fg">
                  {a.local_part}@{a.domain_name}
                </span>
                <div className="flex items-center gap-2">
                  <Badge>alias</Badge>
                  <Button
                    variant="ghost"
                    className="h-7 px-2 text-xs text-red-600 hover:bg-red-500/10 dark:text-red-400"
                    onClick={() => removeMut.mutate(a.id)}
                    disabled={removeMut.isPending}
                  >
                    Remove
                  </Button>
                </div>
              </li>
            ))}
          </ul>
        )}

        <div className="flex items-start gap-2">
          <Input
            placeholder="local part"
            value={localPart}
            onChange={(e) => setLocalPart(e.target.value)}
            className="flex-1"
          />
          <Select value={domainId} onValueChange={setDomainId}>
            <SelectTrigger className="flex-1">
              <SelectValue placeholder="Domain…" />
            </SelectTrigger>
            <SelectContent>
              {realDomains.map((d) => (
                <SelectItem key={d.id} value={d.id}>
                  {d.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button onClick={() => addMut.mutate()} disabled={!canAdd}>
            {addMut.isPending ? "Adding…" : "Add address"}
          </Button>
        </div>

        <p className="text-xs text-fg-subtle">
          Each address here also answers on that domain's alias domains, and
          the user can send from any address listed.
        </p>
      </CardContent>
    </Card>
  );
}
