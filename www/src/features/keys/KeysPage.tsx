import { PageHeader } from "@/components/layout/PageHeader";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useAuth } from "@/hooks/useAuth";
import { ResendKeysPanel } from "./ResendKeysPanel";
import { DkimKeysPanel } from "./DkimKeysPanel";

export default function KeysPage() {
  // Domain admins manage both their own domain's Resend key and its DKIM
  // key; super admins additionally see every domain plus the default
  // (account-wide) Resend key row.
  const { adminScope } = useAuth();

  return (
    <>
      <PageHeader
        title="Keys"
        description={
          adminScope
            ? "Resend API key for outbound delivery and DKIM signing key for direct transport, both scoped to this domain."
            : "Resend API keys for outbound delivery and DKIM signing keys for direct transport."
        }
      />
      <Tabs defaultValue="resend">
        <TabsList>
          <TabsTrigger value="resend">Resend API keys</TabsTrigger>
          <TabsTrigger value="dkim">DKIM keys</TabsTrigger>
        </TabsList>
        <TabsContent value="resend">
          <ResendKeysPanel />
        </TabsContent>
        <TabsContent value="dkim">
          <DkimKeysPanel />
        </TabsContent>
      </Tabs>
    </>
  );
}
