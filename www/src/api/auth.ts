import { api } from "./client";

export interface LoginResponse {
  /** Available to API clients; the browser panel deliberately does not persist it. */
  token: string;
  display_name: string;
  is_admin: boolean;
  /** null = super admin (all domains); set = domain admin for that one domain. */
  admin_domain_id: string | null;
  admin_domain_name: string | null;
  /** Where Roundcube lives; "" = webmail not installed. */
  webmail_url: string;
}

export function login(email: string, password: string): Promise<LoginResponse> {
  return api<LoginResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export function logout(): Promise<void> {
  return api<void>("/auth/logout", { method: "POST" });
}
