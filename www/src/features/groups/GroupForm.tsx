import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createGroup } from "@/api/groups";
import { listDomains } from "@/api/domains";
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

const schema = z.object({
  domain_id: z.string().min(1, "Select a domain"),
  local_part: z
    .string()
    .trim()
    .min(1, "Local part is required")
    .regex(LOCAL_PART_RE, "Only letters, numbers and . _ - allowed"),
  display_name: z.string().trim().optional(),
});

type FormValues = z.infer<typeof schema>;

export function GroupForm({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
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
    if (open) reset({ local_part: "", display_name: "", domain_id: "" });
  }, [open, reset]);

  const mutation = useMutation({
    mutationFn: createGroup,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["groups"] });
      onOpenChange(false);
      toast({ title: "Group created", variant: "success" });
    },
    onError: (err) => {
      const message =
        err instanceof ApiError ? err.message : "Failed to create group";
      setError("local_part", { message });
      toast({ title: "Failed to create group", description: message, variant: "danger" });
    },
  });

  const onSubmit = handleSubmit((values) =>
    mutation.mutateAsync({
      domain_id: values.domain_id,
      local_part: values.local_part,
      display_name: values.display_name || undefined,
    }),
  );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New group</DialogTitle>
          <DialogDescription>
            Create a distribution list on a registered domain.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label htmlFor="group-local">Local part</Label>
              <Input
                id="group-local"
                placeholder="department"
                {...register("local_part")}
              />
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
                      {realDomains.map((d) => (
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
            <Label htmlFor="group-display-name">Display name (optional)</Label>
            <Input
              id="group-display-name"
              placeholder="Office department"
              {...register("display_name")}
            />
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
              {isSubmitting ? "Creating…" : "Create group"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
