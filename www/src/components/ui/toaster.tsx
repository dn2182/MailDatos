import * as ToastPrimitive from "@radix-ui/react-toast";
import { cn } from "@/lib/cn";
import { dismissToast, useToasts, type ToastVariant } from "@/lib/toast";
import XIcon from "@/components/icons/x-icon";

const BORDER_TONE: Record<ToastVariant, string> = {
  default: "border-line/40",
  success: "border-emerald-500/40",
  danger: "border-red-500/40",
};

const DOT_TONE: Record<ToastVariant, string> = {
  default: "bg-fg-subtle",
  success: "bg-emerald-500",
  danger: "bg-red-500",
};

/** Mounted once near the app root; renders whatever `toast()` pushes. */
export function Toaster() {
  const toasts = useToasts();

  return (
    <ToastPrimitive.Provider swipeDirection="right" duration={5000}>
      {toasts.map((t) => (
        <ToastPrimitive.Root
          key={t.id}
          className={cn(
            "toast-item glass-strong pointer-events-auto relative flex w-full items-start gap-3 rounded-xl border p-4 pr-8 shadow-glass",
            "data-[swipe=move]:translate-x-[var(--radix-toast-swipe-move-x)]",
            "data-[swipe=cancel]:translate-x-0",
            BORDER_TONE[t.variant],
          )}
          onOpenChange={(open) => {
            if (!open) dismissToast(t.id);
          }}
        >
          <span
            aria-hidden
            className={cn("mt-1.5 h-2 w-2 shrink-0 rounded-full", DOT_TONE[t.variant])}
          />
          <div className="min-w-0 flex-1 space-y-0.5">
            <ToastPrimitive.Title className="text-sm font-medium text-fg">
              {t.title}
            </ToastPrimitive.Title>
            {t.description && (
              <ToastPrimitive.Description className="text-xs text-fg-muted">
                {t.description}
              </ToastPrimitive.Description>
            )}
          </div>
          <ToastPrimitive.Close
            aria-label="Dismiss"
            className="absolute right-2 top-2 rounded p-1 text-fg-subtle transition-colors hover:bg-fg/10 hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
          >
            <XIcon size={16} />
          </ToastPrimitive.Close>
        </ToastPrimitive.Root>
      ))}
      <ToastPrimitive.Viewport className="fixed bottom-0 right-0 z-[100] m-0 flex w-full max-w-sm list-none flex-col gap-2 p-4 outline-none" />
    </ToastPrimitive.Provider>
  );
}
