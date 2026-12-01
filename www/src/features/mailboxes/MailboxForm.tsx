import { useEffect, useState } from "react";
import { Controller, useFieldArray, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createMailbox } from "@/api/mailboxes";
import { updateAdminRole } from "@/api/admins";
import { listDomains, type Domain } from "@/api/domains";
import { useAuth } from "@/hooks/useAuth";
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

const LOCAL_PART_RE = /^[a-z0-9._-]+$/i;

function realDomainsOf(domains: Domain[] | undefined): Domain[] {
  return domains?.filter((d) => !d.alias_of) ?? [];
}

/**
 * Finds which alias row (if any) a conflict error message refers to.
 * The typed MD_ADDRESS_CONFLICT error names only the bare local_part
 * (e.g. "jane already used by a mailbox"), never the full address.
 */
function findOffendingAliasIndex(
  message: string,
  aliases: { local_part: string; domain_id: string }[],
): number | null {
  const lower = message.toLowerCase();
  for (let i = 0; i < aliases.length; i++) {
    const localPart = aliases[i].local_part.toLowerCase();
    if (localPart && lower.includes(localPart)) return i;
  }
  return null;
}

interface MailboxFormProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/**
 * Create-only. Editing happens on the mailbox detail page, which owns every
 * setting (name, addresses, quota, password, limits, forwarding, auto-reply)
 * in one place.
 */
export function MailboxForm({ open, onOpenChange }: MailboxFormProps) {
  return <CreateMailboxForm open={open} onOpenChange={onOpenChange} />;
}

// ---------------------------------------------------------------------------
// Create
// ---------------------------------------------------------------------------

const createAliasRowSchema = z.object({
  local_part: z
    .string()
    .trim()
    .min(1, "Required")
    .regex(LOCAL_PART_RE, "Only letters, numbers and . _ - allowed"),
  domain_id: z.string().min(1, "Select a domain"),
});

const createSchema = z.object({
  local_part: z
    .string()
    .trim()
    .min(1, "Local part is required")
    .regex(LOCAL_PART_RE, "Only letters, numbers and . _ - allowed"),
  domain_id: z.string().min(1, "Select a domain"),
  password: z.string().min(10, "Password must be at least 10 characters"),
  display_name: z.string().trim().optional(),
  quota_gb: z.coerce.number().min(0, "Quota cannot be negative"),
  aliases: z.array(createAliasRowSchema),
});

type CreateFormValues = z.input<typeof createSchema>;
type CreateFormOutput = z.output<typeof createSchema>;

function CreateMailboxForm({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const { isSuperAdmin } = useAuth();
  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  const realDomains = realDomainsOf(domains.data);
  const [formError, setFormError] = useState<string | null>(null);
  // Panel access for the new user: none (default), super, or a domain id.
  const NO_ROLE = "__none__";
  const SUPER_ROLE = "__super__";
  const [panelRole, setPanelRole] = useState(NO_ROLE);

  const {
    register,
    handleSubmit,
    control,
    reset,
    getValues,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<CreateFormValues, unknown, CreateFormOutput>({
    resolver: zodResolver(createSchema),
    defaultValues: { local_part: "", password: "", quota_gb: 1, aliases: [] },
  });

  const { fields, append, remove } = useFieldArray({
    control,
    name: "aliases",
  });

  useEffect(() => {
    if (open) {
      reset({ local_part: "", password: "", quota_gb: 1, aliases: [] });
      setFormError(null);
      setPanelRole(NO_ROLE);
    }
  }, [open, reset]);

  const mutation = useMutation({
    mutationFn: async (input: Parameters<typeof createMailbox>[0]) => {
      const res = await createMailbox(input);
      // Grant panel access in the same flow — the mailbox exists either way,
      // so a failed grant surfaces as its own toast rather than a rollback.
      if (panelRole !== NO_ROLE) {
        try {
          await updateAdminRole(
            res.id,
            true,
            panelRole === SUPER_ROLE ? null : panelRole,
          );
        } catch (err) {
          toast({
            title: "User created, but granting admin access failed",
            description:
              err instanceof ApiError ? err.message : "Set it from the user's page.",
            variant: "danger",
          });
        }
      }
      return res;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mailboxes"] });
      queryClient.invalidateQueries({ queryKey: ["aliases"] });
      onOpenChange(false);
      toast({ title: "User created", variant: "success" });
    },
    onError: (err) => {
      const message =
        err instanceof ApiError ? err.message : "Failed to create mailbox";
      const idx = findOffendingAliasIndex(message, getValues("aliases"));
      if (idx !== null) {
        setError(`aliases.${idx}.local_part`, { message });
      } else {
        setError("local_part", { message });
        setFormError(message);
      }
    },
  });

  const onSubmit = handleSubmit((values) => {
    const aliases = values.aliases.filter((a) => a.local_part && a.domain_id);
    return mutation.mutateAsync({
      domain_id: values.domain_id,
      local_part: values.local_part,
      password: values.password,
      display_name: values.display_name || undefined,
      quota_gb: values.quota_gb,
      aliases: aliases.length ? aliases : undefined,
    });
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New user</DialogTitle>
          <DialogDescription>
            Create a mailbox on a domain — optionally with admin panel access.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label htmlFor="local-part">Local part</Label>
              <Input id="local-part" placeholder="jane" {...register("local_part")} />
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
                      {realDomains.map((d) => (
                        <SelectItem key={d.id} value={d.id}>
                          {d.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                )}
              />
            </div>
          </div>
          {(errors.local_part || errors.domain_id) && (
            <p className="text-sm text-red-600 dark:text-red-400">
              {errors.local_part?.message ?? errors.domain_id?.message}
            </p>
          )}

          <div className="space-y-1">
            <Label htmlFor="display-name">Display name (optional)</Label>
            <Input id="display-name" placeholder="Jane Doe" {...register("display_name")} />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                type="password"
                placeholder="min 10 chars"
                {...register("password")}
              />
              {errors.password && (
                <p className="text-sm text-red-600 dark:text-red-400">
                  {errors.password.message}
                </p>
              )}
            </div>
            <div className="space-y-1">
              <Label htmlFor="quota">Quota (GB, 0 = unlimited)</Label>
              <Input
                id="quota"
                type="number"
                min={0}
                step="0.5"
                {...register("quota_gb")}
              />
              {errors.quota_gb && (
                <p className="text-sm text-red-600 dark:text-red-400">
                  {errors.quota_gb.message}
                </p>
              )}
            </div>
          </div>

          {isSuperAdmin && (
            <div className="space-y-1">
              <Label>Panel access</Label>
              <Select value={panelRole} onValueChange={setPanelRole}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={NO_ROLE}>
                    Regular user — mailbox only
                  </SelectItem>
                  <SelectItem value={SUPER_ROLE}>
                    Super admin — all domains
                  </SelectItem>
                  {realDomains.map((d) => (
                    <SelectItem key={d.id} value={d.id}>
                      Domain admin — {d.name} only
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          )}

          <div className="space-y-2 border-t border-line/20 pt-4">
            <div className="flex items-center justify-between">
              <Label>Aliases (optional)</Label>
              <Button
                type="button"
                variant="outline"
                className="h-7 px-2 text-xs"
                onClick={() => append({ local_part: "", domain_id: "" })}
              >
                Add address
              </Button>
            </div>
            {fields.length === 0 && (
              <p className="text-xs text-fg-subtle">
                No extra addresses — the mailbox will only answer on its
                primary address.
              </p>
            )}
            {fields.map((field, index) => (
              <div key={field.id} className="flex items-start gap-2">
                <div className="flex-1 space-y-1">
                  <Input
                    placeholder="local part"
                    {...register(`aliases.${index}.local_part`)}
                  />
                  {errors.aliases?.[index]?.local_part && (
                    <p className="text-xs text-red-600">
                      {errors.aliases[index]?.local_part?.message}
                    </p>
                  )}
                </div>
                <div className="flex-1 space-y-1">
                  <Controller
                    control={control}
                    name={`aliases.${index}.domain_id`}
                    render={({ field: domainField }) => (
                      <Select
                        value={domainField.value}
                        onValueChange={domainField.onChange}
                      >
                        <SelectTrigger>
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
                    )}
                  />
                  {errors.aliases?.[index]?.domain_id && (
                    <p className="text-xs text-red-600">
                      {errors.aliases[index]?.domain_id?.message}
                    </p>
                  )}
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  className="h-9 px-2 text-xs text-red-600"
                  onClick={() => remove(index)}
                >
                  Remove
                </Button>
              </div>
            ))}
          </div>

          {formError && <p className="text-sm text-red-600">{formError}</p>}

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Creating…" : "Create user"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
