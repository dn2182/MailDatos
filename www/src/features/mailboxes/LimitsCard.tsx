import { useEffect, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { updateMailboxLimits, type Mailbox } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { toast } from "@/lib/toast";

export function LimitsCard({ mailbox }: { mailbox: Mailbox }) {
  const queryClient = useQueryClient();
  const [send, setSend] = useState(String(mailbox.daily_send_limit));
  const [receive, setReceive] = useState(String(mailbox.daily_receive_limit));
  const [maxMb, setMaxMb] = useState(String(mailbox.max_message_mb));

  useEffect(() => {
    setSend(String(mailbox.daily_send_limit));
    setReceive(String(mailbox.daily_receive_limit));
    setMaxMb(String(mailbox.max_message_mb));
  }, [mailbox.daily_send_limit, mailbox.daily_receive_limit, mailbox.max_message_mb]);

  const mutation = useMutation({
    mutationFn: () =>
      updateMailboxLimits(mailbox.id, {
        daily_send_limit: Number(send),
        daily_receive_limit: Number(receive),
        max_message_mb: Number(maxMb),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mailboxes"] });
      toast({ title: "Limits saved", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to save limits",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Limits</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <p className="text-xs text-fg-subtle">Set any value to 0 for unlimited.</p>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div className="space-y-1">
            <Label htmlFor="send-limit">Send / day</Label>
            <Input
              id="send-limit"
              type="number"
              min={0}
              value={send}
              onChange={(e) => setSend(e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="receive-limit">Receive / day</Label>
            <Input
              id="receive-limit"
              type="number"
              min={0}
              value={receive}
              onChange={(e) => setReceive(e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="max-mb">Max message (MB)</Label>
            <Input
              id="max-mb"
              type="number"
              min={0}
              value={maxMb}
              onChange={(e) => setMaxMb(e.target.value)}
            />
          </div>
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => mutation.mutate()} disabled={mutation.isPending}>
            {mutation.isPending ? "Saving…" : "Save limits"}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
