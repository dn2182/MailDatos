import { useState } from "react";
import { cn } from "@/lib/cn";
import { Button } from "@/components/ui/button";

/** Monospace value with a copy-to-clipboard button — used heavily for DNS records. */
export function CopyField({
  value,
  className,
}: {
  value: string;
  className?: string;
}) {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      /* clipboard unavailable — nothing we can do */
    }
  }

  return (
    <div className={cn("flex items-center gap-2", className)}>
      <code className="flex-1 overflow-x-auto whitespace-nowrap rounded border border-line/30 bg-fg/5 px-2 py-1 font-mono text-xs text-fg">
        {value || "—"}
      </code>
      <Button
        type="button"
        variant="outline"
        className="h-7 shrink-0 px-2 text-xs"
        onClick={copy}
        disabled={!value}
      >
        {copied ? "Copied" : "Copy"}
      </Button>
    </div>
  );
}
