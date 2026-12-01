import { useQuery } from "@tanstack/react-query";
import { getServerReadiness, READINESS_QUERY_KEY } from "@/api/readiness";
import type { ReadinessCheck } from "@/api/readiness";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { RelativeTime } from "@/components/shared/RelativeTime";
import { READINESS_CHECK_LABELS, statusTone } from "@/lib/constants";

const STATUS_LABEL: Record<ReadinessCheck["status"], string> = {
  ok: "Pass",
  warn: "Warning",
  fail: "Fail",
};

export function ReadinessCheckRow({ check }: { check: ReadinessCheck }) {
  const label = READINESS_CHECK_LABELS[check.name] ?? check.name;
  return (
    <li className="space-y-1 border-b border-line/20 py-3 last:border-0">
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-sm font-medium text-fg">{label}</span>
        <Badge variant={statusTone(check.status)}>
          {STATUS_LABEL[check.status]}
        </Badge>
        {check.status === "warn" && (
          <span className="text-xs text-fg-subtle">
            optional — doesn&apos;t block the switch
          </span>
        )}
      </div>
      <p className="text-xs text-fg-muted">{check.detail}</p>
    </li>
  );
}

/** Full readiness panel — direct-delivery checks with a live re-run, for the Security page. */
export function ReadinessPanel() {
  const query = useQuery({
    queryKey: READINESS_QUERY_KEY,
    queryFn: getServerReadiness,
  });
  const report = query.data;

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between gap-2">
        <div>
          <CardTitle>Direct transport readiness</CardTitle>
          {report && (
            <p className="mt-1 text-xs text-fg-subtle">
              Checked <RelativeTime iso={report.checked_at} />
            </p>
          )}
        </div>
        <Button
          variant="outline"
          onClick={() => query.refetch()}
          disabled={query.isFetching}
        >
          {query.isFetching ? "Checking…" : "Re-check now"}
        </Button>
      </CardHeader>
      <CardContent className="space-y-4">
        {query.isLoading && (
          <LoadingState label="Running readiness checks…" />
        )}
        {query.error && (
          <ErrorState error={query.error} onRetry={() => query.refetch()} />
        )}
        {report && (
          <>
            <div className="flex items-center gap-2">
              <Badge variant={report.ready ? "success" : "danger"}>
                {report.ready ? "Ready for direct transport" : "Not ready"}
              </Badge>
              {!report.ready && (
                <span className="text-xs text-fg-muted">
                  Every domain switch to direct is blocked until the checks
                  below (except the blacklist courtesy check) pass.
                </span>
              )}
            </div>
            <ul>
              {report.checks.map((check) => (
                <ReadinessCheckRow key={check.name} check={check} />
              ))}
            </ul>
            <p className="rounded-lg border border-line/20 bg-fg/5 p-3 text-xs text-fg-muted">
              {report.warmup_notice}
            </p>
          </>
        )}
      </CardContent>
    </Card>
  );
}
