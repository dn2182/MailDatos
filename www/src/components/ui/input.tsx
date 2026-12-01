import { forwardRef, type InputHTMLAttributes } from "react";
import { cn } from "@/lib/cn";

export const Input = forwardRef<
  HTMLInputElement,
  InputHTMLAttributes<HTMLInputElement>
>(({ className, ...props }, ref) => (
  <input
    ref={ref}
    className={cn(
      "glass-input flex h-9 w-full rounded-xl px-3 text-sm text-fg",
      "placeholder:text-fg-subtle disabled:opacity-50",
      className,
    )}
    {...props}
  />
));
Input.displayName = "Input";
