import { Code, ConnectError, type Interceptor } from "@connectrpc/connect";

import { config } from "@/config";

import {
  clearToken,
  getToken,
  hasValidSession,
  isTokenExpiringSoon,
} from "./auth";
import { broadcastLogout } from "./auth-channel";
import { refreshAccessToken } from "./refresh-token";
import { buildIamLoginUrl } from "./sso";

let redirecting = false;

export function resetRedirecting() {
  redirecting = false;
}

// wms-web has no login page of its own — a dead session bounces the user back
// to iam-web (the identity provider) to re-authenticate.
function forceLogout() {
  if (typeof window === "undefined" || redirecting) return;
  redirecting = true;
  clearToken();
  broadcastLogout();
  window.location.href = buildIamLoginUrl();
}

export const authInterceptor: Interceptor = (next) => async (req) => {
  if (typeof window !== "undefined") {
    // Mint or rotate the access token when it's missing (e.g. after a reload,
    // since it lives only in memory) or about to expire — but only while we
    // still have a live session (the refresh cookie). Calls made before login
    // (no session) fall through unauthenticated, as the backend expects.
    if (hasValidSession() && (!getToken() || isTokenExpiringSoon())) {
      // refreshAccessToken returns null only on a genuine auth rejection (dead
      // session → log out). A transient failure rethrows: surface it without
      // destroying the session so the next attempt can recover.
      try {
        const refreshed = await refreshAccessToken();
        if (!refreshed) {
          forceLogout();
          throw new ConnectError("session expired", Code.Unauthenticated);
        }
      } catch (err) {
        // Transient failures (network issues, server unavailable, timeouts) —
        // rethrow without destroying the session so the next attempt can recover.
        if (
          err instanceof ConnectError &&
          (err.code === Code.Unavailable || err.code === Code.DeadlineExceeded)
        ) {
          throw err;
        }
        forceLogout();
        throw err instanceof ConnectError
          ? err
          : new ConnectError("general auth failure", Code.Unauthenticated, {}, [], err);
      }
      
    }
    const token = getToken();
    if (token) {
      req.header.set(
        "Authorization",
        token.startsWith("Bearer ") ? token : `Bearer ${token}`,
      );
    }
  }
  try {
    return await next(req);
  } catch (err) {
    if (err instanceof ConnectError && err.code === Code.Unauthenticated) {
      forceLogout();
    }
    throw err;
  }
};

/**
 * loggingInterceptor logs each unary RPC (method, duration, outcome) to the
 * console. Active only outside production builds so prod bundles stay quiet.
 *
 * For streaming responses (`res.stream === true`) the message is an async
 * iterable, so we only log the request side and let it pass through untouched.
 */
export const loggingInterceptor: Interceptor = (next) => async (req) => {
  if (config.isProduction) {
    return next(req);
  }
  const label = `${req.service.typeName}/${req.method.name}`;
  const start =
    typeof performance !== "undefined" ? performance.now() : 0;
  try {
    const res = await next(req);
    const ms = start ? Math.round(performance.now() - start) : 0;
    // eslint-disable-next-line no-console
    console.debug(`[connect] ${label} ✓ ${ms}ms`);
    return res;
  } catch (err) {
    const ms = start ? Math.round(performance.now() - start) : 0;
    // eslint-disable-next-line no-console
    console.debug(`[connect] ${label} ✗ ${ms}ms`, err);
    throw err;
  }
};
