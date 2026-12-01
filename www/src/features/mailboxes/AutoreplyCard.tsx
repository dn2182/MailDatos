import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getAutoreply, putAutoreply } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { toast } from "@/lib/toast";

/** Trims an ISO timestamp to the YYYY-MM-DD a <input type="date"> expects. */
function toDateInput(iso: string | null): string {
  return iso ? iso.slice(0, 10) : "";
}

export function AutoreplyCard({ mailboxId }: { mailboxId: string }) {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: ["mailbox", mailboxId, "autoreply"],
    queryFn: () => getAutoreply(mailboxId),
    enabled: !!mailboxId,
  });

  const [enabled, setEnabled] = useState(false);
  const [subject, setSubject] = useState("");
  const [body, setBody] = useState("");
  const [startsAt, setStartsAt] = useState("");
  const [endsAt, setEndsAt] = useState("");

  useEffect(() => {
    if (query.data) {
      setEnabled(query.data.enabled);
      setSubject(query.data.subject);
      setBody(query.data.body);
      setStartsAt(toDateInput(query.data.starts_at));
      setEndsAt(toDateInput(query.data.ends_at));
    }
  }, [query.data]);

  const mutation = useMutation({
    mutationFn: () =>
      putAutoreply(mailboxId, {
        enabled,
        subject,
        body,
        starts_at: startsAt || null,
        ends_at: endsAt || null,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ["mailbox", mailboxId, "autoreply"],
      });
      toast({ title: "Auto-reply saved", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to save auto-reply",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Auto-reply</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        {query.isLoading && <LoadingState />}
        {query.error && (
          <ErrorState error={query.error} onRetry={() => query.refetch()} />
        )}
        {query.data && (
          <>
            <div className="flex items-center justify-between">
              <Label htmlFor="ar-enabled">Enabled</Label>
              <Switch
                id="ar-enabled"
                checked={enabled}
                onCheckedChange={setEnabled}
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="ar-subject">Subject</Label>
              <Input
                id="ar-subject"
                value={subject}
                onChange={(e) => setSubject(e.target.value)}
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="ar-body">Message</Label>
              <Textarea
                id="ar-body"
                rows={4}
                value={body}
                onChange={(e) => setBody(e.target.value)}
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <Label htmlFor="ar-start">Starts</Label>
                <Input
                  id="ar-start"
                  type="date"
                  value={startsAt}
                  onChange={(e) => setStartsAt(e.target.value)}
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="ar-end">Ends</Label>
                <Input
                  id="ar-end"
                  type="date"
                  value={endsAt}
                  onChange={(e) => setEndsAt(e.target.value)}
                />
              </div>
            </div>
            <div className="flex items-center gap-3">
              <Button
                onClick={() => mutation.mutate()}
                disabled={mutation.isPending}
              >
                {mutation.isPending ? "Saving…" : "Save auto-reply"}
              </Button>
            </div>
          </>
        )}
      </CardContent>
    </Card>
  );
}
