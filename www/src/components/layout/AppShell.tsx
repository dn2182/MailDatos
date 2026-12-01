import { useState } from "react";
import { Navigate, Outlet } from "react-router-dom";
import { useAuth } from "@/hooks/useAuth";
import { NoPanelAccess } from "@/components/shared/NoPanelAccess";
import { MenuIcon } from "@/components/icons/menu-icon";
import { Sidebar } from "./Sidebar";

export function AppShell() {
  const { isAuthenticated, isAdmin } = useAuth();
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  if (!isAuthenticated) return <Navigate to="/login" replace />;
  if (!isAdmin) return <NoPanelAccess />;

  return (
    <div className="flex min-h-screen">
      <Sidebar mobileOpen={mobileNavOpen} onMobileOpenChange={setMobileNavOpen} />
      <div className="flex min-h-screen flex-1 flex-col md:ml-[var(--sidebar-width)]">
        <header className="glass-strong sticky top-0 z-10 flex h-14 shrink-0 items-center gap-3 border-b border-line/30 px-4 md:hidden">
          <button
            onClick={() => setMobileNavOpen(true)}
            aria-label="Open navigation"
            className="-ml-1 rounded-lg p-2 text-fg-muted transition-colors hover:bg-fg/10 hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
          >
            <MenuIcon size={20} className="inline-flex" />
          </button>
          <span className="text-base font-bold tracking-tight text-brand-600 dark:text-brand-400">
            MailDatos
          </span>
        </header>
        <main className="min-w-0 flex-1 overflow-x-hidden p-4 sm:p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
