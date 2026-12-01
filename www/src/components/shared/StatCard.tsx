import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/cn";

const toneClasses = {
  default: "text-fg",
  success: "text-emerald-600 dark:text-emerald-300",
  warning: "text-amber-600 dark:text-amber-300",
  danger: "text-red-600 dark:text-red-300",
} as const;

export function StatCard({
  label,
  value,
  hint,
  to,
  tone = "default",
}: {
  label: string;
  value: ReactNode;
  hint?: string;
  to?: string;
  tone?: keyof typeof toneClasses;
}) {
  const body = (
    <CardContent>
      <p className="text-sm text-fg-muted">{label}</p>
      <p className={cn("mt-1 text-2xl font-semibold", toneClasses[tone])}>
        {value}
      </p>
      {hint && <p className="mt-1 text-xs text-fg-subtle">{hint}</p>}
    </CardContent>
  );

  if (to) {
    return (
      <Link to={to} className="block">
        <Card className="transition-colors hover:bg-fg/5">{body}</Card>
      </Link>
    );
  }

  return <Card>{body}</Card>;
}
