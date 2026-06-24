// Callback-URL helpers shared by the login flow.
//
// Two distinct redirect targets exist after authentication:
//  - Internal: iam-web's own redirects (route guard, session-expiry) always use
//    a relative same-origin path — honored via the locale-aware router.
//  - External SSO: another app sends the user to /login?callbackUrl=<absolute>;
//    we mint a one-time code and hand it back with ?code=, but only to an
//    allowlisted origin.

import { config } from "@/config";

/**
 * isInternalPath guards against open-redirects: only same-origin relative
 * callback paths are honored; anything else (absolute URL, protocol-relative)
 * falls back to a default destination.
 */
export function isInternalPath(path: string | null): path is string {
  return !!path && path.startsWith("/") && !path.startsWith("//");
}

/**
 * isAllowedCallbackUrl guards the SSO code hand-off: the target must be an
 * absolute http(s) URL. Matching is by **origin only** (scheme + host + port);
 * the path and query string are ignored here and preserved on redirect.
 *
 * When the allowlist is empty (env var unset) every http(s) origin is allowed —
 * the allowlist is an opt-in restriction, not a kill switch. Once configured,
 * only the listed origins pass. Relative paths and non-http(s) schemes are
 * always rejected.
 */
export function isAllowedCallbackUrl(value: string | null): value is string {
  if (!value) return false;
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    return false;
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") return false;
  const allowed = config.allowedCallbackOrigins;
  if (allowed.length === 0) return true;
  return allowed.includes(url.origin);
}

/**
 * buildCodeRedirect appends the one-time `?code=` to the callback URL while
 * preserving any query params the caller already put on it (e.g. their own
 * `state`/`redirect`), so they round-trip back to the external app untouched.
 */
export function buildCodeRedirect(callbackUrl: string, code: string): string {
  const url = new URL(callbackUrl);
  url.searchParams.set("code", code);
  return url.toString();
}
