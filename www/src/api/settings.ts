import { api } from "./client";

/**
 * The Resend API key itself lives on the Keys page now (per domain, plus the
 * "All domains (default)" row) — this endpoint only covers the webhook
 * signing secret.
 */
export interface ResendSettings {
  webhook_secret_configured: boolean;
  /** "panel" (stored here), "env" (installer .env), or "" (nowhere). */
  webhook_secret_source: "panel" | "env" | "";
}

export function getResendSettings(): Promise<ResendSettings> {
  return api<ResendSettings>("/settings/resend");
}

export interface ResendUpdateResult {
  saved: boolean;
}

/**
 * Set or clear the webhook signing secret. Omit the field to leave it
 * unchanged; pass an empty string to clear it back to the installer .env
 * fallback. A panel value always overrides .env.
 */
export function updateResendSettings(input: {
  webhook_secret?: string;
}): Promise<ResendUpdateResult> {
  return api<ResendUpdateResult>("/settings/resend", {
    method: "PUT",
    body: JSON.stringify(input),
  });
}
