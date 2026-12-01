import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { marked } from "marked";
import { getHelp } from "@/api/help";
import { PageHeader } from "@/components/layout/PageHeader";
import { Card, CardContent } from "@/components/ui/card";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";

export default function HelpPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["help"],
    queryFn: getHelp,
  });

  // The help markdown is our own embedded setup guide (trusted server content).
  const html = useMemo(
    () => (data ? (marked.parse(data, { async: false }) as string) : ""),
    [data],
  );

  return (
    <>
      <PageHeader title="Help" />
      <Card>
        <CardContent>
          {isLoading && <LoadingState />}
          {error && <ErrorState error={error} onRetry={() => refetch()} />}
          {data && (
            <div
              className="markdown"
              dangerouslySetInnerHTML={{ __html: html }}
            />
          )}
        </CardContent>
      </Card>
    </>
  );
}
