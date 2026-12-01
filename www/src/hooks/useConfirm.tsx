import { useCallback, useState } from "react";
import {
  ConfirmDialog,
  type ConfirmOptions,
} from "@/components/shared/ConfirmDialog";

interface PendingConfirm {
  options: ConfirmOptions;
  resolve: (value: boolean) => void;
}

/**
 * Imperative confirmation. Returns `confirm(options) => Promise<boolean>` and a
 * `dialog` element to render once anywhere in the tree.
 *
 * ```tsx
 * const { confirm, dialog } = useConfirm();
 * const ok = await confirm({ title: "Delete?", destructive: true });
 * return <>{dialog}{...}</>;
 * ```
 */
export function useConfirm() {
  const [pending, setPending] = useState<PendingConfirm | null>(null);

  const confirm = useCallback((options: ConfirmOptions) => {
    return new Promise<boolean>((resolve) => {
      setPending({ options, resolve });
    });
  }, []);

  const settle = useCallback(
    (result: boolean) => {
      pending?.resolve(result);
      setPending(null);
    },
    [pending],
  );

  const dialog = pending ? (
    <ConfirmDialog
      open
      options={pending.options}
      onConfirm={() => settle(true)}
      onCancel={() => settle(false)}
    />
  ) : null;

  return { confirm, dialog };
}
