import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createAlias } from "@/api/aliases";
import { listDomains } from "@/api/domains";
import { listMailboxes } from "@/api/mailboxes";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

const schema = z
  .object({
    domain_id: z.string().min(1, "Select a domain"),
    local_part: z
      .string()
      .trim()
      .min(1, "Address is required")
      .regex(/^(\*|[a-z0-9._-]+)$/i, "Use a local part or * for catch-all"),
    target_type: z.enum(["mailbox", "external"]),
    target_mailbox_id: z.string().optional(),
    target_external: z.string().optional(),
  })
  .superRefine((val, ctx) => {
    if (val.target_type === "mailbox" && !val.target_mailbox_id) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["target_mailbox_id"],
        message: "Select a mailbox",
      });
    }
    if (val.target_type === "external") {
      const parsed = z.string().email().safeParse(val.target_external);
      if (!parsed.success) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["target_external"],
          message: "Enter a valid email address",
        });
      }
    }
  });

type FormValues = z.infer<typeof schema>;

export function AliasForm({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  const mailboxes = useQuery({
    queryKey: ["mailboxes"],
    queryFn: () => listMailboxes(),
  });

  const {
    register,
    handleSubmit,
    control,
    reset,
    watch,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { local_part: "", target_type: "mailbox" },
  });

  useEffect(() => {
    if (open) reset({ local_part: "", target_type: "mailbox" });
  }, [open, reset]);

  const targetType = watch("target_type");

  const mutation = useMutation({
    mutationFn: createAlias,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["aliases"] });
      onOpenChange(false);
      toast({ title: "Alias created", variant: "success" });
    },
    onError: (err) => {
      const message =
        err instanceof ApiError ? err.message : "Failed to create alias";
      setError("local_part", { message });
      toast({ title: "Failed to create alias", description: message, variant: "danger" });
    },
  });

  const onSubmit = handleSubmit((values) =>
    mutation.mutateAsync({
      domain_id: values.domain_id,
      local_part: values.local_part,
      ...(values.target_type === "mailbox"
        ? { target_mailbox_id: values.target_mailbox_id }
        : { target_external: values.target_external }),
    }),
  );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New alias</DialogTitle>
          <DialogDescription>
            Route an address to a mailbox or an external email. Use * for a
            catch-all.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label htmlFor="alias-local">Address</Label>
              <Input id="alias-local" placeholder="sales or *" {...register("local_part")} />
              {errors.local_part && (
                <p className="text-sm text-red-600 dark:text-red-400">
                  {errors.local_part.message}
                </p>
              )}
            </div>
            <div className="space-y-1">
              <Label>Domain</Label>
              <Controller
                control={control}
                name="domain_id"
                render={({ field }) => (
                  <Select value={field.value} onValueChange={field.onChange}>
                    <SelectTrigger>
                      <SelectValue placeholder="Select…" />
                    </SelectTrigger>
                    <SelectContent>
                      {domains.data?.map((d) => (
                        <SelectItem key={d.id} value={d.id}>
                          {d.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                )}
              />
              {errors.domain_id && (
                <p className="text-sm text-red-600 dark:text-red-400">
                  {errors.domain_id.message}
                </p>
              )}
            </div>
          </div>

          <div className="space-y-1">
            <Label>Target</Label>
            <Controller
              control={control}
              name="target_type"
              render={({ field }) => (
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="mailbox">Local mailbox</SelectItem>
                    <SelectItem value="external">External address</SelectItem>
                  </SelectContent>
                </Select>
              )}
            />
          </div>

          {targetType === "mailbox" ? (
            <div className="space-y-1">
              <Label>Mailbox</Label>
              <Controller
                control={control}
                name="target_mailbox_id"
                render={({ field }) => (
                  <Select
                    value={field.value ?? ""}
                    onValueChange={field.onChange}
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="Select a mailbox…" />
                    </SelectTrigger>
                    <SelectContent>
                      {mailboxes.data?.map((m) => (
                        <SelectItem key={m.id} value={m.id}>
                          {m.local_part}@{m.domain_name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                )}
              />
              {errors.target_mailbox_id && (
                <p className="text-sm text-red-600 dark:text-red-400">
                  {errors.target_mailbox_id.message}
                </p>
              )}
            </div>
          ) : (
            <div className="space-y-1">
              <Label htmlFor="alias-external">External address</Label>
              <Input
                id="alias-external"
                type="email"
                placeholder="someone@elsewhere.com"
                {...register("target_external")}
              />
              {errors.target_external && (
                <p className="text-sm text-red-600 dark:text-red-400">
                  {errors.target_external.message}
                </p>
              )}
            </div>
          )}

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Creating…" : "Create alias"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
