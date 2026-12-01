import { NavLink } from "react-router-dom";
import { cn } from "@/lib/cn";
import { useAuth } from "@/hooks/useAuth";
import { logout } from "@/api/auth";
import { ThemeToggle } from "@/components/shared/ThemeToggle";
import XIcon from "@/components/icons/x-icon";

const nav = [
  { to: "/", label: "Dashboard", end: true },
  { to: "/domains", label: "Domains" },
  { to: "/mailboxes", label: "Users & Mailboxes" },
  { to: "/groups", label: "Groups" },
  { to: "/aliases", label: "Forwarding & catch-all" },
  { to: "/queue", label: "Queue" },
  { to: "/security", label: "Security" },
  { to: "/events", label: "Events" },
  { to: "/settings", label: "Integrations" },
  { to: "/keys", label: "Keys" },
  { to: "/help", label: "Help" },
];

export function Sidebar({
  mobileOpen,
  onMobileOpenChange,
}: {
  mobileOpen: boolean;
  onMobileOpenChange: (open: boolean) => void;
}) {
  const { signOut, adminScope, webmailUrl } = useAuth();
  // Domain admins are scoped to one domain: the global surfaces (dashboard,
  // security, events, admin management) are super-admin-only.
  const items = adminScope
    ? nav.filter(
        (n) => !["/", "/security", "/events", "/settings"].includes(n.to),
      )
    : nav;

  async function handleSignOut() {
    // Kill the server-side session, then clear the local token regardless.
    try {
      await logout();
    } catch {
      /* token may already be invalid — clear locally anyway */
    }
    signOut();
  }

  function closeMobile() {
    onMobileOpenChange(false);
  }

  return (
    <>
      {/* Off-canvas scrim, mobile only. */}
      {mobileOpen && (
        <div
          className="animate-fade-in fixed inset-0 z-20 bg-black/40 backdrop-blur-sm md:hidden"
          onClick={closeMobile}
          aria-hidden="true"
        />
      )}
      <aside
        className={cn(
          "glass-strong fixed inset-y-0 left-0 z-30 flex flex-col border-r border-line/30 transition-transform duration-200 ease-out",
          "md:translate-x-0",
          mobileOpen ? "translate-x-0" : "-translate-x-full",
        )}
        style={{ width: "var(--sidebar-width)" }}
      >
        <div className="flex h-14 items-center justify-between gap-2 border-b border-line/30 px-4">
          <div className="flex items-center gap-2">
            <img src="/images/logo.png" alt="" className="h-6 w-6 shrink-0" />
            <div>
              <span className="text-lg font-bold tracking-tight text-brand-600 dark:text-brand-400">
                MailDatos
              </span>
              {adminScope && (
                <p className="text-[10px] leading-tight text-fg-subtle">
                  {adminScope.name} admin
                </p>
              )}
            </div>
          </div>
          <button
            onClick={closeMobile}
            aria-label="Close navigation"
            className="rounded-lg p-1 text-fg-muted transition-colors hover:bg-fg/10 hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60 md:hidden"
          >
            <XIcon size={16} />
          </button>
        </div>
        <nav className="flex-1 space-y-1 p-2">
          {items.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              onClick={closeMobile}
              className={({ isActive }) =>
                cn(
                  "relative block rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60",
                  isActive
                    ? cn(
                        "bg-brand-500/15 text-brand-600 shadow-sm ring-1 ring-inset ring-brand-500/20 dark:text-brand-400",
                        "before:absolute before:left-0 before:top-1/2 before:h-5 before:w-1 before:-translate-y-1/2 before:rounded-r-full before:bg-brand-500",
                      )
                    : "text-fg-muted hover:bg-fg/5 hover:text-fg",
                )
              }
            >
              {item.label}
            </NavLink>
          ))}
          {webmailUrl && (
            <a
              href={webmailUrl}
              target="_blank"
              rel="noreferrer"
              onClick={closeMobile}
              className={cn(
                "relative block rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                "text-fg-muted hover:bg-fg/5 hover:text-fg",
                "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60",
              )}
            >
              Webmail ↗
            </a>
          )}
        </nav>
        <div className="space-y-1 border-t border-line/30 p-2">
          <ThemeToggle />
          <button
            onClick={handleSignOut}
            className="w-full rounded-lg px-3 py-2 text-left text-sm text-fg-muted transition-colors hover:bg-fg/5 hover:text-fg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
          >
            Sign out
          </button>
        </div>
      </aside>
    </>
  );
}
