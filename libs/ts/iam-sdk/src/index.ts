/**
 * @vtuanjsorg/iam-sdk — a thin, server-side-only client for the IAM service's
 * feature flags and org configs.
 *
 * It talks to the IAM Connect server over the Connect unary protocol using JSON
 * (plain `fetch`), attaching the shared `secret-key` header. Every method takes
 * an explicit org id; there is no caching or polling — each call hits IAM.
 *
 * SECURITY: the secret key is a service credential. Use this only from a trusted
 * server runtime (Next.js route handlers, server components, server actions) —
 * never from the browser. `createIamClient` throws if invoked in a browser.
 */

/** Options for {@link createIamClient}. */
export interface IamClientOptions {
  /** Base URL of the IAM service, e.g. "http://iam-service:8083". */
  baseUrl: string;
  /** Shared read key, sent as the "secret-key" header. */
  secretKey: string;
  /** Override the fetch implementation (mainly for testing). Defaults to global fetch. */
  fetch?: typeof fetch;
}

/** A feature flag as returned by the IAM service. */
export interface FeatureFlag {
  id: string;
  name: string;
  description: string;
  enabled: boolean;
  orgPercentage: number;
  orgIds: string[];
}

/** A single org config entry. */
export interface OrgConfig {
  orgId: string;
  key: string;
  value: string;
}

/** Optional pagination for the list methods. */
export interface ListOptions {
  skip?: number;
  limit?: number;
}

/** Error thrown for non-OK Connect responses. `code` is the Connect error code (e.g. "not_found"). */
export class IamError extends Error {
  readonly code: string;
  readonly httpStatus: number;
  constructor(code: string, message: string, httpStatus: number) {
    super(message);
    this.name = "IamError";
    this.code = code;
    this.httpStatus = httpStatus;
  }
}

export interface IamClient {
  /** Evaluate a feature flag for an org. Unknown flags resolve to false (server semantics). */
  isFeatureEnabled(name: string, orgId: string): Promise<boolean>;
  /** Fetch a feature flag by id; resolves null when not found. */
  getFeatureFlag(id: string): Promise<FeatureFlag | null>;
  /** List all feature flags (paginated). */
  listFeatureFlags(opts?: ListOptions): Promise<FeatureFlag[]>;
  /** Fetch one org config value by org + key; resolves null when not found. */
  getOrgConfig(orgId: string, key: string): Promise<string | null>;
  /** List all config entries for one org (paginated). */
  listOrgConfigs(orgId: string, opts?: ListOptions): Promise<OrgConfig[]>;
}

// ── proto3-JSON wire shapes (fields are camelCase; defaults are omitted) ──

interface PaginationWire {
  skip?: number;
  limit?: number;
}

interface FeatureFlagWire {
  id?: string;
  name?: string;
  description?: string;
  enabled?: boolean;
  orgPercentage?: number;
  orgIds?: string[];
}

interface OrgConfigWire {
  orgId?: string;
  key?: string;
  value?: string;
}

function mapFeatureFlag(w: FeatureFlagWire): FeatureFlag {
  return {
    id: w.id ?? "",
    name: w.name ?? "",
    description: w.description ?? "",
    enabled: w.enabled ?? false,
    orgPercentage: w.orgPercentage ?? 0,
    orgIds: w.orgIds ?? [],
  };
}

function mapOrgConfig(w: OrgConfigWire): OrgConfig {
  return { orgId: w.orgId ?? "", key: w.key ?? "", value: w.value ?? "" };
}

function pagination(opts?: ListOptions): PaginationWire | undefined {
  if (!opts) return undefined;
  const p: PaginationWire = {};
  if (opts.skip !== undefined) p.skip = opts.skip;
  if (opts.limit !== undefined) p.limit = opts.limit;
  return p;
}

const ORG_CONFIG_SERVICE = "iam.v1.OrgConfigService";
const FEATURE_FLAG_SERVICE = "iam.v1.FeatureFlagService";

/**
 * Create a thin IAM read client. Throws if called in a browser environment, to
 * keep the secret key off the client bundle.
 */
export function createIamClient(opts: IamClientOptions): IamClient {
  if (typeof window !== "undefined") {
    throw new Error(
      "@vtuanjsorg/iam-sdk is server-side only: it must not run in the browser (the secret key would be exposed).",
    );
  }
  if (!opts.baseUrl) throw new Error("iam-sdk: baseUrl is required");
  if (!opts.secretKey) throw new Error("iam-sdk: secretKey is required");

  const fetchImpl = opts.fetch ?? globalThis.fetch;
  const baseUrl = opts.baseUrl.replace(/\/+$/, "");

  async function unary<TResp>(service: string, method: string, body: unknown): Promise<TResp> {
    const res = await fetchImpl(`${baseUrl}/${service}/${method}`, {
      method: "POST",
      headers: {
        "content-type": "application/json",
        "connect-protocol-version": "1",
        "secret-key": opts.secretKey,
      },
      body: JSON.stringify(body ?? {}),
    });
    if (!res.ok) {
      let code = "unknown";
      let message = res.statusText;
      try {
        const err = (await res.json()) as { code?: string; message?: string };
        if (err.code) code = err.code;
        if (err.message) message = err.message;
      } catch {
        // non-JSON error body; keep status text
      }
      throw new IamError(code, message, res.status);
    }
    return (await res.json()) as TResp;
  }

  return {
    async isFeatureEnabled(name, orgId) {
      const r = await unary<{ enabled?: boolean }>(FEATURE_FLAG_SERVICE, "IsFeatureEnabled", {
        name,
        orgId,
      });
      return r.enabled ?? false;
    },

    async getFeatureFlag(id) {
      try {
        const r = await unary<{ featureFlag?: FeatureFlagWire }>(
          FEATURE_FLAG_SERVICE,
          "GetFeatureFlag",
          { id },
        );
        return r.featureFlag ? mapFeatureFlag(r.featureFlag) : null;
      } catch (e) {
        if (e instanceof IamError && e.code === "not_found") return null;
        throw e;
      }
    },

    async listFeatureFlags(opts) {
      const r = await unary<{ featureFlags?: FeatureFlagWire[] }>(
        FEATURE_FLAG_SERVICE,
        "ListFeatureFlags",
        { pagination: pagination(opts) },
      );
      return (r.featureFlags ?? []).map(mapFeatureFlag);
    },

    async getOrgConfig(orgId, key) {
      try {
        const r = await unary<{ config?: OrgConfigWire }>(ORG_CONFIG_SERVICE, "GetOrgConfig", {
          orgId,
          key,
        });
        return r.config?.value ?? null;
      } catch (e) {
        if (e instanceof IamError && e.code === "not_found") return null;
        throw e;
      }
    },

    async listOrgConfigs(orgId, opts) {
      const r = await unary<{ configs?: OrgConfigWire[] }>(ORG_CONFIG_SERVICE, "ListOrgConfigs", {
        orgId,
        pagination: pagination(opts),
      });
      return (r.configs ?? []).map(mapOrgConfig);
    },
  };
}
