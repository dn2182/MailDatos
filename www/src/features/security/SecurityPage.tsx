import { PageHeader } from "@/components/layout/PageHeader";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { BansTable } from "./BansTable";
import { AuthLogTable } from "./AuthLogTable";
import { AuditLogTable } from "./AuditLogTable";
import { ReadinessPanel } from "./ReadinessPanel";

export default function SecurityPage() {
  return (
    <>
      <PageHeader
        title="Security"
        description="Banned IPs, authentication attempts, the admin audit trail, and direct-transport readiness."
      />
      <Tabs defaultValue="bans">
        <TabsList>
          <TabsTrigger value="bans">Banned IPs</TabsTrigger>
          <TabsTrigger value="auth-log">Auth log</TabsTrigger>
          <TabsTrigger value="audit-log">Audit log</TabsTrigger>
          <TabsTrigger value="readiness">Readiness</TabsTrigger>
        </TabsList>
        <TabsContent value="bans">
          <BansTable />
        </TabsContent>
        <TabsContent value="auth-log">
          <AuthLogTable />
        </TabsContent>
        <TabsContent value="audit-log">
          <AuditLogTable />
        </TabsContent>
        <TabsContent value="readiness">
          <ReadinessPanel />
        </TabsContent>
      </Tabs>
    </>
  );
}
