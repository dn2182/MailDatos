import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createBan,
  listBans,
  liftBan,
  type Ban,
} from "@/api/security";
import { ApiError } from "@/api/client";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";
import { TableSkeleton } from "@/components/shared/TableSkeleton";
import { ConfirmDialog } from "@/components/shared/ConfirmDialog";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { toast } from "@/lib/toast";

const schema = z.object({
  ip: z
    .string()
    .trim()
    .min(1, "IP is required")
    .regex(/^[0-9a-fA-F.:]+$/, "Enter a valid IPv4 or IPv6 address"),
  reason: z.string().trim().min(1, "Reason is required"),
  duration_minutes: z.preprocess(
    (v) => (v === "" || v == null ? undefined : Number(v)),
    z.number().int("Whole minutes only").min(0, "Cannot be negative").optional(),
  ),
});

type FormValues = z.input<typeof schema>;
type FormOutput = z.output<typeof schema>;

export function BansTable() {
  const queryClient = useQueryClient();
  const [activeOnly, setActiveOnly] = useState(true);
  const [formOpen, setFormOpen] = useState(false);
  const [liftTarget, setLiftTarget] = useState<Ban | null>(null);

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["bans", activeOnly],
    queryFn: () => listBans(activeOnly),
  });

  const lift = useMutation({
    mutationFn: (ip: string) => liftBan(ip),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["bans"] });
      setLiftTarget(null);
      toast({ title: "Ban lifted", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to lift ban",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <label className="flex cursor-pointer items-center gap-2 text-sm text-fg-muted">
          <Switch checked={activeOnly} onCheckedChange={setActiveOnly} />
          Active bans only
        </label>
        <Button onClick={() => setFormOpen(true)}>Ban an IP</Button>
      </div>

      <div className="glass overflow-hidden rounded-2xl">
        {isLoading && <TableSkeleton columns={6} />}
        {error && <ErrorState error={error} onRetry={() => refetch()} />}
        {data && data.length === 0 && (
          <EmptyState
            title="No bans"
            description={
              activeOnly
                ? "No IPs are currently banned."
                : "No bans have ever been recorded."
            }
          />
        )}
        {data && data.length > 0 && (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>IP</TableHead>
                <TableHead>Reason</TableHead>
                <TableHead>Source</TableHead>
                <TableHead className="text-right">Fails</TableHead>
                <TableHead>Expires</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data.map((b) => {
                const lifted = b.lifted_at != null;
                return (
                  <TableRow key={b.id}>
                    <TableCell className="font-mono text-xs">{b.ip}</TableCell>
                    <TableCell className="max-w-[16rem] truncate">
                      {b.reason}
                    </TableCell>
                    <TableCell>
                      <Badge>{b.source}</Badge>
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                      {b.fail_count}
                    </TableCell>
                    <TableCell className="whitespace-nowrap text-fg-muted">
                      {lifted ? (
                        <Badge variant="default">lifted</Badge>
                      ) : b.banned_until === null ? (
                        <Badge variant="danger">permanent</Badge>
                      ) : (
                        <RelativeTime iso={b.banned_until} />
                      )}
                    </TableCell>
                    <TableCell className="text-right">
                      {!lifted && (
                        <Button
                          variant="outline"
                          className="h-7 px-3 text-xs"
                          onClick={() => setLiftTarget(b)}
                        >
                          Lift
                        </Button>
                      )}
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        )}
      </div>

      <BanForm open={formOpen} onOpenChange={setFormOpen} />

      <ConfirmDialog
        open={liftTarget !== null}
        busy={lift.isPending}
        options={{
          title: "Lift ban",
          description: liftTarget
            ? `Lift all active bans for ${liftTarget.ip}? This IP will be able to connect again.`
            : undefined,
          confirmLabel: "Lift ban",
          destructive: true,
        }}
        onConfirm={() => liftTarget && lift.mutate(liftTarget.ip)}
        onCancel={() => setLiftTarget(null)}
      />
    </div>
  );
}

function BanForm({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<FormValues, unknown, FormOutput>({
    resolver: zodResolver(schema),
    defaultValues: { ip: "", reason: "", duration_minutes: "" },
  });

  useEffect(() => {
    if (open) reset({ ip: "", reason: "", duration_minutes: "" });
  }, [open, reset]);

  const mutation = useMutation({
    mutationFn: createBan,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["bans"] });
      onOpenChange(false);
      toast({ title: "IP banned", variant: "success" });
    },
    onError: (err) => {
      const message = err instanceof ApiError ? err.message : "Failed to ban IP";
      setError("ip", { message });
      toast({ title: "Failed to ban IP", description: message, variant: "danger" });
    },
  });

  const onSubmit = handleSubmit((values) =>
    mutation.mutateAsync({
      ip: values.ip,
      reason: values.reason,
      duration_minutes:
        values.duration_minutes && values.duration_minutes > 0
          ? values.duration_minutes
          : undefined,
    }),
  );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Ban an IP</DialogTitle>
          <DialogDescription>
            Block an IP from connecting. Leave the duration blank for a
            permanent ban.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1">
            <Label htmlFor="ban-ip">IP address</Label>
            <Input
              id="ban-ip"
              placeholder="203.0.113.10"
              className="font-mono"
              {...register("ip")}
            />
            {errors.ip && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.ip.message}
              </p>
            )}
          </div>

          <div className="space-y-1">
            <Label htmlFor="ban-reason">Reason</Label>
            <Input
              id="ban-reason"
              placeholder="Repeated auth failures"
              {...register("reason")}
            />
            {errors.reason && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.reason.message}
              </p>
            )}
          </div>

          <div className="space-y-1">
            <Label htmlFor="ban-duration">
              Duration (minutes, blank = permanent)
            </Label>
            <Input
              id="ban-duration"
              type="number"
              min={0}
              placeholder="permanent"
              {...register("duration_minutes")}
            />
            {errors.duration_minutes && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.duration_minutes.message}
              </p>
            )}
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Banning…" : "Ban IP"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
