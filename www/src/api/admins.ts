import { api } from "./client";

/**
 * Promote a user to admin (domainId null = super admin, set = domain admin
 * for that domain) or demote an admin back to a regular user — the mailbox
 * survives either way. Super-admin-only; admin management lives on the
 * Users & Mailboxes pages (each user's Panel access card).
 */
export function updateAdminRole(
  id: string,
  isAdmin: boolean,
  domainId: string | null = null,
): Promise<void> {
  return api<void>(`/admins/${id}/role`, {
    method: "PATCH",
    body: JSON.stringify({ is_admin: isAdmin, domain_id: domainId }),
  });
}
