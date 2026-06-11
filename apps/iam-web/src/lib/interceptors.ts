import type { Interceptor } from "@connectrpc/connect";

import { getToken } from "./auth";

/**
 * authInterceptor attaches the stored bearer token to every outgoing request
 * when running in the browser. Server-side renders have no token store, so it
 * is a no-op there.
 *
 * See https://connectrpc.com/docs/web/interceptors/ — an interceptor is
 * `(next) => (req) => Promise<res>`; mutate `req.header` before calling
 * `next(req)`.
 */
export const authInterceptor: Interceptor = (next) => async (req) => {
  if (typeof window !== "undefined") {
    const token = getToken();
    if (token) {
      req.header.set(
        "Authorization",
        token.startsWith("Bearer ") ? token : `Bearer ${token}`,
      );
    }
  }
  return next(req);
};

/**
 * loggingInterceptor logs each unary RPC (method, duration, outcome) to the
 * console. Active only outside production builds so prod bundles stay quiet.
 *
 * For streaming responses (`res.stream === true`) the message is an async
 * iterable, so we only log the request side and let it pass through untouched.
 */
export const loggingInterceptor: Interceptor = (next) => async (req) => {
  if (process.env.NODE_ENV === "production") {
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
