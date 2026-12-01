const SESSION_KEY = "md_session_active";
const IS_ADMIN_KEY = "md_is_admin";
const ADMIN_SCOPE_KEY = "md_admin_scope"; // JSON {id, name} for a domain admin; absent = super admin
const WEBMAIL_URL_KEY = "md_webmail_url"; // where Roundcube lives; absent = webmail not installed

// Remove bearer tokens left by pre-cookie releases as soon as the upgraded UI
// loads. Session secrets must never remain JavaScript-readable.
localStorage.removeItem("md_token");

export function getSession(): string | null {
  return localStorage.getItem(SESSION_KEY);
}

export function setSession(active: boolean) {
  if (!active) {
    localStorage.removeItem(SESSION_KEY);
    localStorage.removeItem(IS_ADMIN_KEY);
    localStorage.removeItem(ADMIN_SCOPE_KEY);
    localStorage.removeItem(WEBMAIL_URL_KEY);
  } else {
    // This is only a UI hint. The actual opaque session token is held in an
    // HttpOnly SameSite cookie and is never readable by JavaScript.
    localStorage.setItem(SESSION_KEY, "1");
  }
}

export function getWebmailURL(): string {
  return localStorage.getItem(WEBMAIL_URL_KEY) ?? "";
}

export function setWebmailURL(url: string) {
  if (url === "") {
    localStorage.removeItem(WEBMAIL_URL_KEY);
  } else {
    localStorage.setItem(WEBMAIL_URL_KEY, url);
  }
}

export function getIsAdmin(): boolean {
  return localStorage.getItem(IS_ADMIN_KEY) === "1";
}

export function setIsAdmin(isAdmin: boolean) {
  localStorage.setItem(IS_ADMIN_KEY, isAdmin ? "1" : "0");
}

export interface AdminScope {
  id: string;
  name: string;
}

/** The domain this admin is restricted to, or null for a super admin. */
export function getAdminScope(): AdminScope | null {
  const raw = localStorage.getItem(ADMIN_SCOPE_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as AdminScope;
  } catch {
    return null;
  }
}

export function setAdminScope(scope: AdminScope | null) {
  if (scope === null) {
    localStorage.removeItem(ADMIN_SCOPE_KEY);
  } else {
    localStorage.setItem(ADMIN_SCOPE_KEY, JSON.stringify(scope));
  }
}

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

// Typed MD_* backend errors surface as raw proc messages (e.g.
// "domain is not hosted: MD_DOMAIN_NOT_HOSTED: domain for x is not hosted");
// swap the ones a user might hit for plain-language text.
const FRIENDLY_ERRORS: [string, string][] = [
  [
    "MD_DOMAIN_NOT_HOSTED",
    "That domain isn't hosted here yet — host it before creating an account on it.",
  ],
  [
    "MD_LAST_ACTIVE_ADMIN",
    "Can't deactivate the last active admin. Make another account an admin first.",
  ],
];

function friendlyMessage(raw: string): string {
  const hit = FRIENDLY_ERRORS.find(([code]) => raw.includes(code));
  return hit ? hit[1] : raw;
}

export async function api<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set("Content-Type", "application/json");
  const res = await fetch(`/api/v1${path}`, {
    ...options,
    headers,
    credentials: "same-origin",
  });

  if (res.status === 401) {
    setSession(false);
    window.location.href = "/login";
    throw new ApiError(401, "session expired");
  }
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new ApiError(res.status, friendlyMessage(body.error ?? res.statusText));
  }
  if (res.status === 204) {
    return undefined as T;
  }
  if (res.headers.get("Content-Type")?.includes("markdown")) {
    return (await res.text()) as T;
  }
  return res.json() as Promise<T>;
}
