import { forwardRef, type ButtonHTMLAttributes } from "react";
import { Slot } from "@radix-ui/react-slot";
import { cn } from "@/lib/cn";

const variants = {
  default:
    "bg-brand-600/90 text-white shadow-lg shadow-brand-600/25 hover:bg-brand-600 backdrop-blur",
  outline:
    "glass-input text-fg hover:bg-fg/5",
  ghost: "text-fg hover:bg-fg/10",
  destructive:
    "bg-red-600/90 text-white shadow-lg shadow-red-600/25 hover:bg-red-600 backdrop-blur",
} as const;

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: keyof typeof variants;
  asChild?: boolean;
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant = "default", asChild, ...props }, ref) => {
    const Comp = asChild ? Slot : "button";
    return (
      <Comp
        ref={ref}
        className={cn(
          "inline-flex h-9 items-center justify-center gap-2 rounded-xl px-4 text-sm font-medium",
          "transition-all focus-visible:outline-none focus-visible:ring-2",
          "focus-visible:ring-accent/60 disabled:pointer-events-none disabled:opacity-50",
          variants[variant],
          className,
        )}
        {...props}
      />
    );
  },
);
Button.displayName = "Button";
