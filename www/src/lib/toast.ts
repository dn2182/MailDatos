import { useSyncExternalStore } from "react";

export type ToastVariant = "default" | "success" | "danger";

export interface ToastItem {
  id: string;
  title: string;
  description?: string;
  variant: ToastVariant;
}

let toasts: ToastItem[] = [];
let listeners: Array<() => void> = [];
let counter = 0;

function notify() {
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void) {
  listeners.push(listener);
  return () => {
    listeners = listeners.filter((l) => l !== listener);
  };
}

function getSnapshot() {
  return toasts;
}

export function dismissToast(id: string) {
  toasts = toasts.filter((t) => t.id !== id);
  notify();
}

/**
 * Fire a toast from anywhere — mutation callbacks, event handlers, etc.
 * Not a hook, so it works outside React render (e.g. `onSuccess` of a
 * `useMutation` call).
 */
export function toast(input: {
  title: string;
  description?: string;
  variant?: ToastVariant;
}): string {
  const id = `toast-${++counter}-${Date.now()}`;
  toasts = [...toasts, { id, variant: "default", ...input }];
  notify();
  // Safety-net dismissal in case the Toaster's own timer doesn't run
  // (e.g. it mounts after this call). Idempotent against manual dismissal.
  setTimeout(() => dismissToast(id), 5000);
  return id;
}

/** Subscribes a component (the `<Toaster />`) to the live toast list. */
export function useToasts(): ToastItem[] {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
