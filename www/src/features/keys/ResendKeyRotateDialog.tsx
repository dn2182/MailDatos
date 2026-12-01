import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { rotateResendKey, type ResendKey } from "@/api/resendKeys";
import { ApiError } from "@/api/client";
import { toast } from "@/lib/toast";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { PasswordInput } from "@/components/shared/PasswordInput";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

const schema = z.object({
  key_value: z.string().trim().min(1, "New key is required"),
});

type FormValues = z.infer<typeof schema>;

/** Minimal dialog for POST /resend-keys/{id}/rotate — only ever asks for the new key value. */
export function ResendKeyRotateDialog({
  open,
  onOpenChange,
  keyRow,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  keyRow: ResendKey | null;
}) {
  const queryClient = useQueryClient();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { key_value: "" },
  });

  useEffect(() => {
    if (open) reset({ key_value: "" });
  }, [open, reset]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      if (!keyRow) throw new Error("no key selected");
      return rotateResendKey(keyRow.id, values.key_value);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["resend-keys"] });
      onOpenChange(false);
      toast({ title: "Resend key rotated", variant: "success" });
    },
    onError: (err) =>
      toast({
        title: "Failed to rotate Resend key",
        description: err instanceof ApiError ? err.message : undefined,
        variant: "danger",
      }),
  });

  const onSubmit = handleSubmit((values) => mutation.mutate(values));

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Rotate Resend key{keyRow ? ` — ${keyRow.label}` : ""}</DialogTitle>
          <DialogDescription>
            The current key stops working immediately once the new one is
            saved. Nothing else about the key changes.
          </DialogDescription>
        </DialogHeader>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1">
            <Label htmlFor="resend-key-rotate-value">New key</Label>
            <PasswordInput
              id="resend-key-rotate-value"
              placeholder="re_xxxxxxxxxxxxxxxxxxxxxxxx"
              className="font-mono"
              {...register("key_value")}
            />
            {errors.key_value && (
              <p className="text-sm text-red-600 dark:text-red-400">
                {errors.key_value.message}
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
              {isSubmitting ? "Rotating…" : "Rotate"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
