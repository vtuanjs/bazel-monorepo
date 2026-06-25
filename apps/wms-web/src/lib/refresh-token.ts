"use client";

import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { AuthService } from "@vtuanjsorg/api-client";

import { config } from "@/config";

import {
  clearToken,
  getToken,
  hasValidSession,
  isTokenExpiringSoon,
  setSessionExpires,
  setToken,
  setTokenExpires,
} from "./auth";

const REFRESH_LOCK = "iam-token-refresh";

let refreshPromise: Promise<string | null> | null = null;

/**
 * refreshAccessToken rotates the access (and refresh) token using the stored
 * refresh token. Returns the new access token, or null when the session is
 * dead (no refresh token, or a genuine auth rejection — both clear storage).
 * Transient failures rethrow so the caller can retry without losing the session.
 *
 * The refresh token itself lives in an HttpOnly cookie, so it's never read or
 * sent by JS — the browser attaches it automatically (the transport uses
 * `credentials: "include"`). The rotated refresh token comes back as a
 * Set-Cookie; we only persist the new access token and the session expiry.
 *
 * Concurrency is guarded at two levels:
 *  - In-tab: a module-level `refreshPromise` dedups parallel calls in this tab.
 *  - Cross-tab: a Web Lock serializes refreshes across tabs. Refresh tokens are
 *    single-use (the server rotates them), so two tabs refreshing concurrently
 *    with the same cookie would make the second fail and log everyone out. The
 *    lock makes tabs take turns; since the cookie is shared and rotated on each
 *    success, whichever runs second uses the freshly-rotated cookie value.
 */
export async function refreshAccessToken(): Promise<string | null> {
  if (refreshPromise) return refreshPromise;

  refreshPromise = withRefreshLock(performRefresh).finally(() => {
    refreshPromise = null;
  });

  return refreshPromise;
}

/**
 * withRefreshLock serializes `fn` across tabs via the Web Locks API. When it's
 * unavailable (SSR, jsdom, older browsers) the in-tab `refreshPromise` dedup
 * still applies, so we just run directly.
 */
function withRefreshLock<T>(fn: () => Promise<T>): Promise<T> {
  const locks =
    typeof navigator !== "undefined" ? navigator.locks : undefined;
  if (!locks) return fn();
  // The lib's request<T> infers T from the callback's already-Promise return,
  // double-wrapping the type; the runtime value is a plain Promise<T>.
  return locks.request(REFRESH_LOCK, fn) as Promise<T>;
}

async function performRefresh(): Promise<string | null> {
  // Re-check under the lock: this tab may have just refreshed its in-memory
  // access token, in which case we skip the network call.
  const current = getToken();
  if (current && !isTokenExpiringSoon()) return current;

  // No live session (refresh cookie expired/absent) — nothing to refresh.
  if (!hasValidSession()) return null;

  try {
    const transport = createConnectTransport({
      baseUrl: config.apiUrl,
      fetch: (input, init) => {
        const headers = new Headers(init?.headers);
        headers.set("X-App-Name", config.appName);
        return fetch(input, { ...init, credentials: "include", headers });
      },
    });
    const client = createClient(AuthService, transport);
    // The refresh token rides along in the cookie; the body carries nothing.
    const res = await client.generateToken({});
    setToken(res.accessToken);
    setTokenExpires(res.accessTokenExpiresAt);
    setSessionExpires(res.refreshTokenExpiresAt);
    return res.accessToken;
  } catch (err) {
    // Only a genuine auth rejection (refresh cookie invalid/expired/revoked)
    // means the session is dead — clear it and signal logout. Transient
    // failures (network, timeout, 5xx) must NOT destroy the session; rethrow
    // so the caller surfaces the error and the session survives for a retry.
    if (err instanceof ConnectError && err.code === Code.Unauthenticated) {
      clearToken();
      return null;
    }
    throw err;
  }
}
