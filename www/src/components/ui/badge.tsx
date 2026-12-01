import type { HTMLAttributes } from "react";
import { cn } from "@/lib/cn";

const variants = {
  default: "bg-fg/10 text-fg-muted ring-fg/15",
  success: "bg-emerald-500/15 text-emerald-600 ring-emerald-500/25 dark:text-emerald-300",
  warning: "bg-amber-500/15 text-amber-600 ring-amber-500/25 dark:text-amber-300",
  danger: "bg-red-500/15 text-red-600 ring-red-500/25 dark:text-red-300",
  info: "bg-brand-500/15 text-brand-600 ring-brand-500/25 dark:text-brand-400",
} as const;

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  variant?: keyof typeof variants;
}

export function Badge({ className, variant = "default", ...props }: BadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset",
        variants[variant],
        className,
      )}
      {...props}
    />
  );
}
