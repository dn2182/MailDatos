import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { useAuth } from "@/hooks/useAuth";
import { logout } from "@/api/auth";

export function NoPanelAccess() {
  const { signOut } = useAuth();

  async function handleSignOut() {
    try {
      await logout();
    } catch {
      /* token may already be invalid — clear locally anyway */
    }
    signOut();
  }

  return (
    <div className="flex min-h-screen items-center justify-center p-4">
      <Card className="w-full max-w-sm">
        <CardContent className="p-6 text-center">
          <span className="text-2xl font-bold text-brand-600">MailDatos</span>
          <p className="mt-4 text-sm font-medium text-fg">
            No panel access yet
          </p>
          <p className="mt-1 text-sm text-fg-muted">
            This account can sign in but hasn&apos;t been given admin access.
            Ask an admin to grant it.
          </p>
          <Button
            variant="outline"
            className="mt-4 w-full"
            onClick={handleSignOut}
          >
            Sign out
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
