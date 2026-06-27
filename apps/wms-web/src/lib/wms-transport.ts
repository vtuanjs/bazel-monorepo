import { createConnectTransport } from "@connectrpc/connect-web";

import { config } from "@/config";

import { authInterceptor, contextInterceptor, loggingInterceptor } from "./interceptors";

export const DEFAULT_TIMEOUT_MS = 15_000;

/**
 * makeWmsTransport creates the Connect web transport for the wms-service backend.
 * Uses the same auth interceptors as the IAM transport but targets wmsApiUrl.
 */
export function makeWmsTransport() {
  return createConnectTransport({
    baseUrl: config.wmsApiUrl,
    defaultTimeoutMs: DEFAULT_TIMEOUT_MS,
    interceptors: [loggingInterceptor, authInterceptor, contextInterceptor],
    fetch: (input, init) => {
      const headers = new Headers(init?.headers);
      headers.set("X-App-Name", config.appName);
      return fetch(input, { ...init, credentials: "include", headers });
    },
  });
}
