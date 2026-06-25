// Centralized environment configuration — the single place that reads
// `process.env`. Import `config` everywhere instead of touching process.env.
//
// Two non-obvious constraints shape this file:
//
//  1. Each NEXT_PUBLIC_* var must appear as a *literal*
//     `process.env.NEXT_PUBLIC_FOO` expression so Next can statically inline it
//     into the client bundle at build time (and so docker-entrypoint.sh can swap
//     the baked `__NEXT_PUBLIC_FOO__` placeholder at container startup). Dynamic
//     access like `process.env[name]` would NOT be inlined. So we spell each one
//     out — no loops, no computed keys.
//
//  2. Values are exposed via getters (read at access time, not cached at module
//     load) so tests can override them with `vi.stubEnv(...)`.

const DEFAULT_API_URL = "http://localhost:4000";

export const config = {
  /** Base URL of the iam-service Connect-RPC backend. */
  get apiUrl(): string {
    return process.env.NEXT_PUBLIC_API_URL || DEFAULT_API_URL;
  },

  /**
   * When true, mirror the access token to localStorage so it survives a hard
   * reload. Off by default — the token is in-memory only, which keeps the XSS
   * blast radius small. Dev/debug aid.
   */
  get persistAccessToken(): boolean {
    return process.env.NEXT_PUBLIC_PERSIST_ACCESS_TOKEN === "true";
  },

  /**
   * Origins allowed as SSO code-handoff callback targets, parsed from the
   * comma-separated NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS list. Empty (unset)
   * means allow any http(s) origin — the allowlist is an opt-in restriction.
   */
  get allowedCallbackOrigins(): string[] {
    return (process.env.NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS ?? "")
      .split(",")
      .map((origin) => origin.trim())
      .filter(Boolean);
  },

  get appName(): string {
    return process.env.NEXT_PUBLIC_APP_NAME || "iam";
  },

  /** True in production builds (NODE_ENV is set by the framework, not NEXT_PUBLIC_). */
  get isProduction(): boolean {
    return process.env.NODE_ENV === "production";
  },
} as const;

export const routes = {
  login: "/login",
  dashboard: "/dashboard",
  forgotPassword: "/forgot-password",
  resend: "/resend",
} as const;

export const queryParams = {
  callbackUrl: "callbackUrl",
  reason: "reason",
  code: "code",
} as const;
