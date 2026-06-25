// Config-injection seam for the shared web runtime.
//
// A `libs/` package can't import an app's `@/config`, yet the shared auth /
// transport / error code needs per-app values (storage-key namespace, channel
// name, API URL, where "login" is). So each app registers its config ONCE via
// `configureWeb()` at startup, and the shared code reads it back through
// `webRuntime()` — always lazily, inside functions, never at module load — so
// import order can never observe an unconfigured runtime.
//
// The numeric/string getters (apiUrl, appName, …) are read at access time so an
// app can back them with `process.env` getters and tests can override with
// `vi.stubEnv(...)`.

export interface WebRuntimeConfig {
  /** Connect-RPC backend base URL. */
  readonly apiUrl: string;
  /** Sent as the `X-App-Name` header on every request. */
  readonly appName: string;
  /** True in production builds (silences the logging interceptor). */
  readonly isProduction: boolean;
  /** When true, mirror the access token to localStorage so it survives reload. */
  readonly persistAccessToken: boolean;
  /** localStorage key namespace, e.g. `"iam"` or `"wms"`. */
  readonly storageKeyPrefix: string;
  /** BroadcastChannel name for cross-tab logout, e.g. `"iam-auth"`. */
  readonly authChannelName: string;
  /** Web Locks name that serializes token refresh across tabs. */
  readonly refreshLockName: string;
  /**
   * Send the browser to the app's login destination. Called when a session is
   * dead (refresh rejected, or an Unauthenticated RPC). Apps with their own
   * login page navigate there; SSO clients bounce to the identity provider.
   */
  redirectToLogin: () => void;
}

let registered: WebRuntimeConfig | null = null;

/** configureWeb registers the host app's runtime config. Call once at startup. */
export function configureWeb(config: WebRuntimeConfig): void {
  registered = config;
}

/**
 * webRuntime returns the registered config. Throws if `configureWeb` was never
 * called — a programming error (the app's `@/lib` barrel must register before
 * any shared runtime function runs).
 */
export function webRuntime(): WebRuntimeConfig {
  if (!registered) {
    throw new Error(
      "@vtuanjsorg/lib: configureWeb() must be called before using the shared web runtime",
    );
  }
  return registered;
}
