import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { CopyField } from "@/components/shared/CopyField";
import { EmptyState } from "@/components/shared/EmptyState";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { cn } from "@/lib/cn";
import type { DnsResults } from "@/api/domains";

function StatusDot({ ok }: { ok: boolean }) {
  return (
    <span
      className={cn(
        "inline-block h-2.5 w-2.5 shrink-0 rounded-full",
        ok ? "bg-green-500" : "bg-red-500",
      )}
      aria-label={ok ? "matches" : "mismatch"}
    />
  );
}

export function DnsCheckBoard({
  results,
  resendConfigured,
  onRecheck,
  isChecking,
}: {
  results: DnsResults | null;
  resendConfigured: boolean;
  onRecheck: () => void;
  isChecking: boolean;
}) {
  const hasChecked = !!results;
  const hasRecords = !!results?.checks?.length;

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between gap-2">
        <div>
          <CardTitle>DNS check</CardTitle>
          {results?.checked_at && (
            <p className="mt-1 text-xs text-fg-subtle">
              Last checked <RelativeTime iso={results.checked_at} />
            </p>
          )}
        </div>
        <Button variant="outline" onClick={onRecheck} disabled={isChecking}>
          {isChecking ? "Checking…" : "Re-check now"}
        </Button>
      </CardHeader>
      <CardContent className="p-0">
        {!hasChecked ? (
          <EmptyState
            title="No DNS check has run yet"
            description="Publish the required records, then run a check."
            action={
              <Button variant="outline" onClick={onRecheck} disabled={isChecking}>
                {isChecking ? "Checking…" : "Run check"}
              </Button>
            }
          />
        ) : !hasRecords ? (
          <EmptyState
            title="No records to verify yet"
            description={
              resendConfigured
                ? "The check ran but found no expected records for this domain."
                : "This domain isn't registered with Resend, so there are no expected records to check yet. Set RESEND_API_KEY on the server to register domains automatically."
            }
            action={
              <Button variant="outline" onClick={onRecheck} disabled={isChecking}>
                {isChecking ? "Checking…" : "Re-check now"}
              </Button>
            }
          />
        ) : (
          <ul>
            {(results.checks ?? []).map((check, i) => (
              <li
                key={`${check.record}-${check.name}-${i}`}
                className="space-y-2 border-b border-line/20 p-4 last:border-0"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <StatusDot ok={check.ok} />
                  <span className="text-sm font-medium text-fg">
                    {check.record}
                  </span>
                  <span className="text-xs text-fg-subtle">
                    {check.type} · {check.name}
                  </span>
                </div>
                <div className="grid gap-2 sm:grid-cols-2">
                  <div>
                    <p className="mb-1 text-xs uppercase tracking-wide text-fg-subtle">
                      Expected
                    </p>
                    <CopyField value={check.expected} />
                  </div>
                  <div>
                    <p className="mb-1 text-xs uppercase tracking-wide text-fg-subtle">
                      Found
                    </p>
                    <code
                      className={cn(
                        "block overflow-x-auto whitespace-nowrap rounded border px-2 py-1 font-mono text-xs",
                        check.ok
                          ? "border-line/30 bg-fg/5 text-fg"
                          : "border-red-200 bg-red-50 text-red-700",
                      )}
                    >
                      {check.found || "—"}
                    </code>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
