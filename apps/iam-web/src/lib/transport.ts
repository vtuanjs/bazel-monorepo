import type { Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";

import { getToken } from "./auth";

// Default Connect endpoint for the iam-service backend. Overridden per
// environment via NEXT_PUBLIC_API_URL (substituted at container start by
// docker-entrypoint.sh).
const DEFAULT_BASE_URL = "http://localhost:8083";

/**
 * authInterceptor attaches the stored bearer token to every outgoing request
 * when running in the browser. Server-side renders have no token store, so it
 * is a no-op there.
 */
const authInterceptor: Interceptor = (next) => async (req) => {
  if (typeof window !== "undefined") {
    const token = getToken();
    if (token) {
      req.header.set("Authorization", token.startsWith("Bearer ") ? token : `Bearer ${token}`);
    }
  }
  return next(req);
};

/**
 * makeTransport creates the Connect web transport used by the connect-query
 * TransportProvider. Call once per browser session.
 */
export function makeTransport() {
  return createConnectTransport({
    baseUrl: process.env.NEXT_PUBLIC_API_URL ?? DEFAULT_BASE_URL,
    interceptors: [authInterceptor],
  });
}
