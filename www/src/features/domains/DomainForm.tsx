import { useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createDomain, listDomains } from "@/api/domains";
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

const NONE = "__none__";

const schema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Domain is required")
    .regex(
      /^([a-z0-9-]+\.)+[a-z]{2,}$/i,
      "Enter a valid domain (e.g. mail.example.com)",
    ),
  alias_of_domain_id: z.string().optional(),
});

type FormValues = z.infer<typeof schema>;

export function DomainForm({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });
  const realDomains = domains.data?.filter((d) => !d.alias_of) ?? [];

  const {
    register,
    handleSubmit,
    control,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({ resolver: zodResolver(schema) });

  useEffect(() => {
    if (open) reset({ name: "", alias_of_domain_id: undefined });
  }, [open, reset]);

  const mutation = useMutation({
    mutationFn: createDomain,
    onSuccess: (created) => {
      queryClient.invalidateQueries({ queryKey: ["domains"] });
      onOpenChange(false);
      toast({
        title: "Domain added",
        description: "Follow the DNS steps to finish setup.",
        variant: "success",
      });
      navigate(`/domains/${created.id}`);
    },
    onError: (err) => {
      const message = err instanceof ApiError ? err.message : "Failed to add domain";
      setError("name", { message });
      toast({ title: "Failed to add domain", description: message, variant: "danger" });
    },
  });

  const onSubmit = handleSubmit((values) =>
    mutation.mutateAsync({
      name: values.name,
      alias_of_domain_id: values.alias_of_domain_id || undefined,
    }),
  );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add domain</DialogTitle>
          <DialogDescription>
            Registers the domain with Resend when a key is configured, otherwise
            it is created locally.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1">
            <Label htmlFor="domain-name">Domain name</Label>
            <Input
              id="domain-name"
              placeholder="mail.example.com"
              autoFocus
              {...register("name")}
            />
            {errors.name && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.name.message}
              </p>
            )}
          </div>

          <div className="space-y-1">
            <Label>Alias of (optional)</Label>
            <Controller
              control={control}
              name="alias_of_domain_id"
              render={({ field }) => (
                <Select
                  value={field.value ?? NONE}
                  onValueChange={(v) =>
                    field.onChange(v === NONE ? undefined : v)
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="None (real domain)" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={NONE}>None (real domain)</SelectItem>
                    {realDomains.map((d) => (
                      <SelectItem key={d.id} value={d.id}>
                        {d.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            />
            <p className="text-xs text-fg-subtle">
              Every address on the target domain also answers here once
              verified.
            </p>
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
              {isSubmitting ? "Adding…" : "Add domain"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
