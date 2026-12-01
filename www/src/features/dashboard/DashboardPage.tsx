import { useQuery } from "@tanstack/react-query";
import { getDashboard } from "@/api/dashboard";
import { PageHeader } from "@/components/layout/PageHeader";
import { LoadingState } from "@/components/shared/LoadingState";
import { ErrorState } from "@/components/shared/ErrorState";
import { StatCards } from "./StatCards";
import { QueueHealth } from "./QueueHealth";

export default function DashboardPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ["dashboard"],
    queryFn: getDashboard,
  });

  return (
    <>
      <PageHeader
        title="Dashboard"
        description="Overview of mail flow, storage, and delivery health."
      />
      {isLoading && <LoadingState />}
      {error && <ErrorState error={error} onRetry={() => refetch()} />}
      {data && (
        <div className="space-y-6">
          <StatCards stats={data} />
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <QueueHealth stats={data} />
          </div>
        </div>
      )}
    </>
  );
}
