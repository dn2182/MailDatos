import { lazy, Suspense } from "react";
import { createBrowserRouter, Navigate } from "react-router-dom";
import { AppShell } from "@/components/layout/AppShell";
import { getAdminScope } from "@/api/client";

const LoginPage = lazy(() => import("@/features/auth/LoginPage"));
const DashboardPage = lazy(() => import("@/features/dashboard/DashboardPage"));
const DomainsPage = lazy(() => import("@/features/domains/DomainsPage"));
const DomainDetail = lazy(() => import("@/features/domains/DomainDetail"));
const MailboxesPage = lazy(() => import("@/features/mailboxes/MailboxesPage"));
const MailboxDetail = lazy(() => import("@/features/mailboxes/MailboxDetail"));
const GroupsPage = lazy(() => import("@/features/groups/GroupsPage"));
const AliasesPage = lazy(() => import("@/features/aliases/AliasesPage"));
const QueuePage = lazy(() => import("@/features/queue/QueuePage"));
const SecurityPage = lazy(() => import("@/features/security/SecurityPage"));
const EventsPage = lazy(() => import("@/features/events/EventsPage"));
const KeysPage = lazy(() => import("@/features/keys/KeysPage"));
const HelpPage = lazy(() => import("@/features/help/HelpPage"));
const SettingsPage = lazy(() => import("@/features/settings/SettingsPage"));

const page = (el: React.ReactNode) => (
  <Suspense fallback={<p className="p-6 text-sm text-fg-subtle">Loading…</p>}>
    {el}
  </Suspense>
);

// The dashboard aggregates every domain — domain admins land on Mailboxes
// instead (their scoped home). Evaluated per render, not at module load, so
// it reflects whoever is signed in right now.
function IndexRoute() {
  return getAdminScope() ? (
    <Navigate to="/mailboxes" replace />
  ) : (
    page(<DashboardPage />)
  );
}

export const router = createBrowserRouter([
  { path: "/login", element: page(<LoginPage />) },
  {
    path: "/",
    element: <AppShell />,
    children: [
      { index: true, element: <IndexRoute /> },
      { path: "domains", element: page(<DomainsPage />) },
      { path: "domains/:id", element: page(<DomainDetail />) },
      { path: "mailboxes", element: page(<MailboxesPage />) },
      { path: "mailboxes/:id", element: page(<MailboxDetail />) },
      { path: "groups", element: page(<GroupsPage />) },
      { path: "aliases", element: page(<AliasesPage />) },
      { path: "queue", element: page(<QueuePage />) },
      { path: "security", element: page(<SecurityPage />) },
      { path: "events", element: page(<EventsPage />) },
      { path: "keys", element: page(<KeysPage />) },
      { path: "settings", element: page(<SettingsPage />) },
      { path: "help", element: page(<HelpPage />) },
    ],
  },
]);
