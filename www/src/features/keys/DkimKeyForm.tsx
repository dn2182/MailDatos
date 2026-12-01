import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createDkimKey } from "@/api/dkimKeys";
import { listDomains } from "@/api/domains";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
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

const schema = z.object({
  domain_id: z.string().min(1, "Select a domain"),
});

type FormValues = z.infer<typeof schema>;

export function DkimKeyForm({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const domains = useQuery({ queryKey: ["domains"], queryFn: listDomains });

  const {
    handleSubmit,
    control,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { domain_id: "" },
  });

  useEffect(() => {
    if (open) reset({ domain_id: "" });
  }, [open, reset]);

  const mutation = useMutation({
    mutationFn: createDkimKey,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["dkim-keys"] });
      onOpenChange(false);
      toast({ title: "DKIM key generated", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to generate DKIM key",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  const onSubmit = handleSubmit((values) => mutation.mutateAsync(values));

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New DKIM key</DialogTitle>
          <DialogDescription>
            Generates an RSA signing key for the domain and returns the TXT
            record to publish. The selector and algorithm are assigned
            automatically.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1">
            <Label>Domain</Label>
            <Controller
              control={control}
              name="domain_id"
              render={({ field }) => (
                <Select value={field.value} onValueChange={field.onChange}>
                  <SelectTrigger>
                    <SelectValue placeholder="Select a domain…" />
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
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? "Generating…" : "Generate key"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
