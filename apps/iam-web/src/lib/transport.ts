import { createConnectTransport } from "@connectrpc/connect-web";

import { config } from "@/config";

import { authInterceptor, loggingInterceptor } from "./interceptors";

/**
 * DEFAULT_TIMEOUT_MS caps every RPC. Connect propagates this to the server as a
 * deadline header; on expiry the client throws a ConnectError with
 * Code.DeadlineExceeded. Per-call `timeoutMs` overrides this default.
 * See https://connectrpc.com/docs/web/cancellation-and-timeouts/.
 */
export const DEFAULT_TIMEOUT_MS = 15_000;

/**
 * makeTransport creates the Connect web transport used by the connect-query
 * TransportProvider. Call once per browser session.
 *
 * Interceptors run as a layered onion — the last entry is closest to the
 * network, so `authInterceptor` sets the header and `loggingInterceptor` wraps
 * (and times) the whole call including auth.
 */
export function makeTransport() {
  return createConnectTransport({
    baseUrl: config.apiUrl,
    defaultTimeoutMs: DEFAULT_TIMEOUT_MS,
    interceptors: [loggingInterceptor, authInterceptor],
    // Send/receive the HttpOnly refresh cookie cross-origin. Login and logout
    // rely on the browser storing and clearing the Set-Cookie the API returns.
    fetch: (input, init) =>
      fetch(input, { ...init, credentials: "include" }),
  });
}
