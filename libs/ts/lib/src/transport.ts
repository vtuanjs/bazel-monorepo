import { createConnectTransport } from "@connectrpc/connect-web";

import { contextInterceptor } from "./context-headers";
import { authInterceptor, loggingInterceptor } from "./interceptors";
import { webRuntime } from "./runtime-config";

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
    baseUrl: webRuntime().apiUrl,
    defaultTimeoutMs: DEFAULT_TIMEOUT_MS,
    interceptors: [loggingInterceptor, authInterceptor, contextInterceptor],
    fetch: (input, init) => {
      const headers = new Headers(init?.headers);
      headers.set("X-App-Name", webRuntime().appName);
      return fetch(input, { ...init, credentials: "include", headers });
    },
  });
}
