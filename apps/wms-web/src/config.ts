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
const DEFAULT_IAM_WEB_URL = "http://localhost:3000";
const DEFAULT_WMS_API_URL = "http://localhost:4001";

export const config = {
  /** Base URL of the iam-service Connect-RPC backend (auth + current user). */
  get apiUrl(): string {
    return process.env.NEXT_PUBLIC_IAM_API_URL || DEFAULT_API_URL;
  },

  /** Base URL of the wms-service Connect-RPC backend. */
  get wmsApiUrl(): string {
    return process.env.NEXT_PUBLIC_WMS_API_URL || DEFAULT_WMS_API_URL;
  },

  /**
   * Origin of iam-web, the SSO identity provider. wms-web has no login page of
   * its own — it bounces unauthenticated users to `${iamWebUrl}/login` with a
   * `callbackUrl` pointing back at this app's `/callback`, and iam-web hands a
   * one-time code back to that URL.
   */
  get iamWebUrl(): string {
    return process.env.NEXT_PUBLIC_IAM_WEB_URL || DEFAULT_IAM_WEB_URL;
  },

  /**
   * When true, mirror the access token to localStorage so it survives a hard
   * reload. Off by default — the token is in-memory only, which keeps the XSS
   * blast radius small. The refresh token is always persisted (it's the session
   * anchor; unlike iam-web there is no backend to hold it in a cookie).
   */
  get persistAccessToken(): boolean {
    return process.env.NEXT_PUBLIC_PERSIST_ACCESS_TOKEN === "true";
  },

  get appName(): string {
    return process.env.NEXT_PUBLIC_APP_NAME || "wms";
  },

  /** True in production builds (NODE_ENV is set by the framework, not NEXT_PUBLIC_). */
  get isProduction(): boolean {
    return process.env.NODE_ENV === "production";
  },
} as const;

export const routes = {
  dashboard: "/dashboard",
  callback: "/callback",
  accessDenied: "/access-denied",

  // Master data
  items: "/master-data/items",
  itemGroups: "/master-data/item-groups",
  partners: "/master-data/partners",
  zones: "/master-data/zones",
  locations: "/master-data/locations",
  unitLoads: "/master-data/unit-loads",

  // Inbound
  inboundOrders: "/inbound/orders",
  receiptNotes: "/inbound/receipts",
  putAway: "/inbound/put-away",

  // Outbound
  outboundOrders: "/outbound/orders",
  picklist: "/outbound/picklist",
  packing: "/outbound/packing",
  deliveryNotes: "/outbound/delivery-notes",

  // Stock control
  inventory: "/stock/inventory",
  stockAdjustments: "/stock/adjustments",
  stockTransfers: "/stock/transfers",
} as const;

export const queryParams = {
  callbackUrl: "callbackUrl",
  code: "code",
  reason: "reason",
} as const;
