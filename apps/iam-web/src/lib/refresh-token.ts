"use client";

import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { AuthService } from "@vtuanjsorg/api-client";

import {
  clearToken,
  getRefreshToken,
  getToken,
  isTokenExpiringSoon,
  setRefreshToken,
  setRefreshTokenExpires,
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
 * Concurrency is guarded at two levels:
 *  - In-tab: a module-level `refreshPromise` dedups parallel calls in this tab.
 *  - Cross-tab: a Web Lock serializes refreshes across tabs. Refresh tokens are
 *    single-use (the server rotates them), so two tabs refreshing with the same
 *    token would make the second fail and log everyone out. The lock makes tabs
 *    take turns; whichever runs second re-checks and finds the token already
 *    fresh in (shared) localStorage, so it skips the network call entirely.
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
  // Re-check under the lock: another tab may have just refreshed and written a
  // fresh token to shared localStorage, in which case we skip the network call.
  const current = getToken();
  if (current && !isTokenExpiringSoon()) return current;

  const refresh = getRefreshToken();
  if (!refresh) return null;

  try {
    const transport = createConnectTransport({
      baseUrl: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8083",
    });
    const client = createClient(AuthService, transport);
    const res = await client.generateToken({ refreshToken: refresh });
    setToken(res.accessToken);
    setTokenExpires(res.accessTokenExpiresAt);
    if (res.refreshToken) {
      setRefreshToken(res.refreshToken);
      setRefreshTokenExpires(res.refreshTokenExpiresAt);
    }
    return res.accessToken;
  } catch (err) {
    // Only a genuine auth rejection (refresh token invalid/expired/revoked)
    // means the session is dead — clear it and signal logout. Transient
    // failures (network, timeout, 5xx) must NOT destroy the session; rethrow
    // so the caller surfaces the error and the tokens survive for a retry.
    if (err instanceof ConnectError && err.code === Code.Unauthenticated) {
      clearToken();
      return null;
    }
    throw err;
  }
}
