import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { listDomains } from "@/api/domains";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { EmptyState } from "@/components/shared/EmptyState";

/**
 * Real domains can have other registered domains pointing at them
 * (`domains.alias_of`). Every local part on this domain also answers on
 * each alias domain listed here.
 */
export function AliasedByCard({
  domainId,
  domainName,
}: {
  domainId: string;
  domainName: string;
}) {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["domains"],
    queryFn: listDomains,
  });

  const aliases = data?.filter((d) => d.alias_of === domainId) ?? [];

  return (
    <Card>
      <CardHeader>
        <CardTitle>Aliased by</CardTitle>
      </CardHeader>
      <CardContent className="p-0">
        {isLoading && <LoadingState />}
        {error && <ErrorState error={error} onRetry={() => refetch()} />}
        {data && aliases.length === 0 && (
          <EmptyState
            title="No alias domains"
            description={`No other domains point at ${domainName} yet. Add one from Domains → Add domain.`}
          />
        )}
        {aliases.length > 0 && (
          <ul className="divide-y divide-line/20">
            {aliases.map((d) => (
              <li
                key={d.id}
                className="flex items-center justify-between px-4 py-2"
              >
                <Link
                  to={`/domains/${d.id}`}
                  className="font-mono text-sm text-brand-600 hover:underline"
                >
                  {d.name}
                </Link>
                <Badge variant={d.dns_ok ? "success" : "warning"}>
                  {d.dns_ok ? "DNS OK" : "Action needed"}
                </Badge>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
