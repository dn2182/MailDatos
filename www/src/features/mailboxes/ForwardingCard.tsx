import { useEffect, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { updateMailboxForward, type Mailbox } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { toast } from "@/lib/toast";

export function ForwardingCard({ mailbox }: { mailbox: Mailbox }) {
  const queryClient = useQueryClient();
  const [forwardTo, setForwardTo] = useState(mailbox.forward_to);
  const [keepCopy, setKeepCopy] = useState(mailbox.forward_keep_copy);

  useEffect(() => {
    setForwardTo(mailbox.forward_to);
    setKeepCopy(mailbox.forward_keep_copy);
  }, [mailbox.forward_to, mailbox.forward_keep_copy]);

  const mutation = useMutation({
    mutationFn: () =>
      updateMailboxForward(mailbox.id, {
        forward_to: forwardTo.trim(),
        keep_copy: keepCopy,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mailboxes"] });
      toast({ title: "Forwarding saved", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to save forwarding",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  return (
    <Card>
      <CardHeader>
        <CardTitle>Forwarding</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-1">
          <Label htmlFor="forward-to">Forward to</Label>
          <Input
            id="forward-to"
            type="email"
            placeholder="Leave empty to disable"
            value={forwardTo}
            onChange={(e) => setForwardTo(e.target.value)}
          />
          <p className="text-xs text-fg-subtle">
            Clearing this field disables forwarding.
          </p>
        </div>
        <div className="flex items-center justify-between">
          <div>
            <Label htmlFor="keep-copy">Keep a copy in this mailbox</Label>
          </div>
          <Switch
            id="keep-copy"
            checked={keepCopy}
            onCheckedChange={setKeepCopy}
          />
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => mutation.mutate()} disabled={mutation.isPending}>
            {mutation.isPending ? "Saving…" : "Save"}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
