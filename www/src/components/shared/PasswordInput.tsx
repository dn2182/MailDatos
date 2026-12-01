import { forwardRef, useState, type InputHTMLAttributes } from "react";
import { cn } from "@/lib/cn";
import { Input } from "@/components/ui/input";
import EyeIcon from "@/components/icons/eye-icon";
import EyeOffIcon from "@/components/icons/eye-off-icon";

/** Masked input with a reveal toggle, for secrets typed once (API keys, tokens). */
export const PasswordInput = forwardRef<
  HTMLInputElement,
  InputHTMLAttributes<HTMLInputElement>
>(({ className, ...props }, ref) => {
  const [revealed, setRevealed] = useState(false);

  return (
    <div className="relative">
      <Input
        ref={ref}
        type={revealed ? "text" : "password"}
        className={cn("pr-9", className)}
        {...props}
      />
      <button
        type="button"
        aria-label={revealed ? "Hide value" : "Reveal value"}
        className="absolute right-2 top-1/2 -translate-y-1/2 rounded text-fg-muted hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
        onClick={() => setRevealed((r) => !r)}
      >
        {revealed ? <EyeOffIcon size={16} /> : <EyeIcon size={16} />}
      </button>
    </div>
  );
});
PasswordInput.displayName = "PasswordInput";
