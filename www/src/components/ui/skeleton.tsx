import type { HTMLAttributes } from "react";
import { cn } from "@/lib/cn";

/** Pulsing placeholder block. Respects prefers-reduced-motion globally (see globals.css). */
export function Skeleton({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn("animate-pulse rounded-md bg-fg/10", className)}
      {...props}
    />
  );
}
