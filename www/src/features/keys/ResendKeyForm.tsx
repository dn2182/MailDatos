import { useEffect } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createResendKey,
  updateResendKey,
  type ResendKey,
} from "@/api/resendKeys";
import { listDomains } from "@/api/domains";
import { ApiError } from "@/api/client";
import { useAuth } from "@/hooks/useAuth";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { PasswordInput } from "@/components/shared/PasswordInput";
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

// Radix Select items can't use an empty string value, so "all domains" needs a sentinel.
const NO_SCOPE = "__all__";

const schema = z.object({
  label: z.string().trim().min(1, "Label is required"),
  key_value: z.string().trim(),
  domain_id: z.string(),
  status: z.enum(["active", "disabled", "revoked"]),
});

type FormValues = z.infer<typeof schema>;

function activeKeyFor(keys: ResendKey[], domainId: string | null): ResendKey | undefined {
  // domain_id is `omitempty` on the wire — a default-row key arrives with
  // the field absent (undefined), not explicit null.
  return keys.find((k) => k.status === "active" && (k.domain_id ?? null) === domainId);
}

export function ResendKeyForm({
  open,
  onOpenChange,
  editing,
  keys,
  onRotateInstead,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editing: ResendKey | null;
  /** The already-loaded list from the panel — used to steer create toward rotate instead of a doomed 409. */
  keys: ResendKey[];
  onRotateInstead: (key: ResendKey) => void;
}) {
  const queryClient = useQueryClient();
  const { adminScope } = useAuth();
  // Super admins pick a domain (or "All domains" for the default row); a
  // domain admin's scope is fixed, same as the DKIM tab.
  const domains = useQuery({
    queryKey: ["domains"],
    queryFn: listDomains,
    enabled: !adminScope,
  });

  const {
    register,
    handleSubmit,
    control,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      label: "",
      key_value: "",
      domain_id: adminScope?.id ?? NO_SCOPE,
      status: "active",
    },
  });

  useEffect(() => {
    if (open) {
      reset({
        label: editing?.label ?? "",
        key_value: "",
        domain_id: editing?.domain_id ?? adminScope?.id ?? NO_SCOPE,
        status: editing?.status ?? "active",
      });
    }
  }, [open, editing, adminScope, reset]);

  const domainIdField = useWatch({ control, name: "domain_id" });
  const targetDomainId = adminScope ? adminScope.id : domainIdField === NO_SCOPE ? null : domainIdField;
  const conflictingKey = !editing ? activeKeyFor(keys, targetDomainId) : undefined;

  function targetDomainLabel(): string {
    if (adminScope) return adminScope.name;
    if (targetDomainId === null) return "All domains (default)";
    return domains.data?.find((d) => d.id === targetDomainId)?.name ?? "This domain";
  }

  const mutation = useMutation({
    mutationFn: async (values: FormValues) => {
      const domain_id = adminScope ? adminScope.id : values.domain_id === NO_SCOPE ? null : values.domain_id;
      if (editing) {
        await updateResendKey(editing.id, {
          label: values.label,
          domain_id,
          status: values.status,
          ...(values.key_value ? { key_value: values.key_value } : {}),
        });
        return;
      }
      await createResendKey({
        label: values.label,
        key_value: values.key_value,
        domain_id,
        status: values.status,
      });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["resend-keys"] });
      onOpenChange(false);
      toast({
        title: editing ? "Resend key updated" : "Resend key added",
        variant: "success",
      });
    },
    onError: (err) => {
      const isDuplicate = err instanceof ApiError && err.status === 409;
      const message = isDuplicate
        ? "This domain already has an active key — rotate it instead."
        : err instanceof ApiError
          ? err.message
          : "Failed to save Resend key";
      setError("key_value", { message });
      toast({
        title: "Failed to save Resend key",
        description: message,
        variant: "danger",
      });
    },
  });

  const onSubmit = handleSubmit((values) => {
    if (!editing && values.key_value.length === 0) {
      setError("key_value", { message: "Key is required" });
      return;
    }
    if (conflictingKey) return;
    mutation.mutate(values);
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{editing ? "Edit Resend key" : "New Resend key"}</DialogTitle>
          <DialogDescription>
            {editing
              ? "Update the label, domain scope, or status. Leave the key blank to keep the one already stored."
              : adminScope
                ? "Add a Resend API key for outbound sending from this domain."
                : "Add a Resend API key for outbound sending, optionally scoped to one domain."}
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1">
            <Label htmlFor="resend-key-label">Label</Label>
            <Input id="resend-key-label" placeholder="Production" {...register("label")} />
            {errors.label && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.label.message}
              </p>
            )}
          </div>
          <div className="space-y-1">
            <Label htmlFor="resend-key-value">Key</Label>
            <PasswordInput
              id="resend-key-value"
              placeholder={
                editing
                  ? "enter a new key to replace the stored one"
                  : "re_xxxxxxxxxxxxxxxxxxxxxxxx"
              }
              className="font-mono"
              {...register("key_value")}
            />
            {errors.key_value && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.key_value.message}
              </p>
            )}
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label>Domain scope</Label>
              {adminScope ? (
                <Input value={adminScope.name} disabled readOnly />
              ) : (
                <Controller
                  control={control}
                  name="domain_id"
                  render={({ field }) => (
                    <Select value={field.value} onValueChange={field.onChange}>
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value={NO_SCOPE}>All domains</SelectItem>
                        {domains.data?.map((d) => (
                          <SelectItem key={d.id} value={d.id}>
                            {d.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  )}
                />
              )}
            </div>
            <div className="space-y-1">
              <Label>Status</Label>
              <Controller
                control={control}
                name="status"
                render={({ field }) => (
                  <Select value={field.value} onValueChange={field.onChange}>
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="active">Active</SelectItem>
                      <SelectItem value="disabled">Disabled</SelectItem>
                      <SelectItem value="revoked">Revoked</SelectItem>
                    </SelectContent>
                  </Select>
                )}
              />
            </div>
          </div>
          {conflictingKey && (
            <div className="rounded-md border border-amber-500/40 bg-amber-500/10 p-3 text-sm text-fg">
              <p>{targetDomainLabel()} already has an active key.</p>
              <Button
                type="button"
                variant="outline"
                className="mt-2"
                onClick={() => onRotateInstead(conflictingKey)}
              >
                Rotate it instead
              </Button>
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
            <Button type="submit" disabled={isSubmitting || !!conflictingKey}>
              {isSubmitting ? "Saving…" : editing ? "Save" : "Add key"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
