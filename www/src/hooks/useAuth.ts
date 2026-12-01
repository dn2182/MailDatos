import { useCallback, useSyncExternalStore } from "react";
import {
  getAdminScope,
  getIsAdmin,
  getSession,
  getWebmailURL,
  setAdminScope,
  setIsAdmin,
  setSession,
  setWebmailURL,
  type AdminScope,
} from "@/api/client";

let listeners: Array<() => void> = [];

function notify() {
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void) {
  listeners.push(listener);
  return () => {
    listeners = listeners.filter((l) => l !== listener);
  };
}

let scopeCache: AdminScope | null = null;
let scopeCacheRaw: string | null = null;

// useSyncExternalStore needs a stable reference for unchanged values; parse
// the stored JSON only when the raw string actually changes.
function getScopeSnapshot(): AdminScope | null {
  const raw = localStorage.getItem("md_admin_scope");
  if (raw !== scopeCacheRaw) {
    scopeCacheRaw = raw;
    scopeCache = getAdminScope();
  }
  return scopeCache;
}

export function useAuth() {
  const session = useSyncExternalStore(subscribe, getSession);
  const isAdmin = useSyncExternalStore(subscribe, getIsAdmin);
  const adminScope = useSyncExternalStore(subscribe, getScopeSnapshot);
  const webmailUrl = useSyncExternalStore(subscribe, getWebmailURL);

  const signIn = useCallback(
    (
      isAdmin: boolean,
      scope: AdminScope | null,
      webmail: string,
    ) => {
      setSession(true);
      setIsAdmin(isAdmin);
      setAdminScope(scope);
      setWebmailURL(webmail);
      notify();
    },
    [],
  );

  const signOut = useCallback(() => {
    setSession(false);
    notify();
  }, []);

  return {
    isAuthenticated: session !== null,
    isAdmin,
    /** Domain this admin is restricted to; null = super admin. */
    adminScope,
    isSuperAdmin: isAdmin && adminScope === null,
    /** Where Roundcube lives; "" = webmail not installed. */
    webmailUrl,
    signIn,
    signOut,
  };
}
