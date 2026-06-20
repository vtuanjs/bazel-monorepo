# IAM SDK

A read-only SDK for reading IAM **feature flags** and **org configs** from another
service, authenticated with a shared **secret key**. Two flavors:

| Flavor | Package | For | Behaviour |
|---|---|---|---|
| **Go** | `github.com/vtuanjsorg/monorepo/libs/gosdk/iam` (pkg `iamsdk`) | backend services | Polls IAM on an interval, caches everything **in memory**, answers reads **locally** (no per-call network). |
| **TS** | `@vtuanjsorg/iam-sdk` (`libs/tssdk/iam`) | the `iam-web` app | **Thin, server-side-only** client; one network call per read, scoped to a specific org. No cache. |

Both reuse the `iam.v1` proto contract over the Connect protocol. They can read **only**
these endpoints (all gated by the secret key on the server):

- `FeatureFlagService`: `IsFeatureEnabled`, `GetFeatureFlag`, `ListFeatureFlags`
- `OrgConfigService`: `GetOrgConfig`, `ListOrgConfigs`, `ListAllOrgConfigs`

Writes (creating flags/configs) require an admin JWT and are **not** part of this SDK.

---

## 1. Prerequisites — the secret key & base URL

The IAM server authorises these reads by matching a `secret-key` request header against its
`SECRET_READ` env var (`apps/iam-service/internal/config/config.go`). **Your service must send
the same value.**

**Get the value:**
```bash
just decrypt-env iam-service   # writes apps/iam-service/.env
grep SECRET_READ apps/iam-service/.env   # local default: secret-read
```
For deployed environments it lives in the iam-service secret (`deployments/helm/values/<env>/.../iam-service/.env.enc`). Provision the **same** value into your consuming service's secret, e.g. as `IAM_SECRET_KEY`.

**Base URL:**

| Environment | URL |
|---|---|
| In-cluster | `http://iam-service:8083` |
| Local (`just dev iam-service`) | `http://localhost:8083` |

> The IAM server speaks Connect over HTTP/1.1 **and** h2c on `:8083`. Both SDKs use the
> Connect protocol, which works over HTTP/1.1 — no TLS/h2c setup required.

---

## 2. Go SDK (backend service)

### 2.1 Add the import & build

Import the package and let Gazelle wire the Bazel dep:

```go
import iamsdk "github.com/vtuanjsorg/monorepo/libs/go/iam-sdk"
```
```bash
bazel run //:gazelle          # resolves the import to //libs/go/iam-sdk:iam-sdk
bazel build //apps/<your-app>/...
```
No `go.mod` / `MODULE.bazel` changes are needed — the SDK pulls in only existing deps.

### 2.2 Configure

Add two env vars to your service (and its `.env.enc`):

```bash
IAM_BASE_URL=http://iam-service:8083
IAM_SECRET_KEY=<same value as iam-service SECRET_READ>
```

### 2.3 Wire into `main.go`

Create the client once at startup, `Start` it (this does a **synchronous initial load**, so
the cache is warm before you serve traffic), and `Close` it on shutdown:

```go
iamClient, err := iamsdk.New(iamsdk.Options{
    BaseURL:   os.Getenv("IAM_BASE_URL"),
    SecretKey: os.Getenv("IAM_SECRET_KEY"),
    Logger:    slog.Default(), // optional; receives poll-failure logs
})
if err != nil {
    log.Fatalf("iam sdk: %v", err)
}
// Start blocks on the first load. If IAM is unreachable at boot it returns an error —
// fail fast, or handle it if you prefer to start degraded.
if err := iamClient.Start(ctx); err != nil {
    log.Fatalf("iam sdk start: %v", err)
}
defer iamClient.Close()

// inject iamClient into your usecases / handlers
```

### 2.4 Use it (reads are local & lock-free)

```go
// Feature flag for an org — never errors; unknown flags return false.
if iamClient.IsEnabled("checkout_v2", orgID) {
    // ...
}

// Org config value; ok=false when the org/key isn't present.
if theme, ok := iamClient.GetConfig(orgID, "THEME"); ok {
    // ...
}

// Inspect a flag (diagnostics).
if fv, ok := iamClient.Flag("checkout_v2"); ok {
    log.Printf("enabled=%v pct=%d", fv.Enabled, fv.OrgPercentage)
}
```

### 2.5 `Options` reference

| Field | Type | Default | Notes |
|---|---|---|---|
| `BaseURL` | `string` | — | **Required.** IAM base URL. |
| `SecretKey` | `string` | — | **Required.** Matches IAM's `SECRET_READ`. |
| `PollInterval` | `time.Duration` | `30s` | Cache refresh interval. |
| `PageSize` | `int` | `200` | Page size when listing. |
| `HTTPClient` | `*http.Client` | 15s-timeout client | Override for custom transport (e.g. HTTP/2, mTLS proxy). |
| `Logger` | `iamsdk.Logger` | no-op | `Error(msg string, args ...any)`; `*slog.Logger` satisfies it. |

### 2.6 Behaviour you should know

- **Polling & freshness:** the cache refreshes every `PollInterval`. A flag/config change in
  IAM is visible within one interval.
- **Stale-on-error:** if a poll fails, the SDK logs and keeps serving the **last good
  snapshot** — it never empties the cache.
- **Reads before `Start`:** safe (return zero values / `false`), but call `Start` first.
- **Local evaluation:** `IsEnabled` replicates the server's logic exactly (see §4), so it
  agrees with a direct `IsFeatureEnabled` RPC.

### 2.7 Test

```bash
bazel test //libs/go/iam-sdk:iam-sdk_test
```

---

## 3. TS SDK (iam-web — server-side only)

> ⚠️ **The secret key is a service credential. Use this SDK only from a trusted server
> runtime** — Next.js route handlers, server components, or server actions. Never import it
> into client components, and never expose the key via a `NEXT_PUBLIC_*` env var.
> `createIamClient` throws if it detects a browser environment.

### 3.1 Add the dependency

```jsonc
// apps/iam-web/package.json
"dependencies": {
  "@vtuanjsorg/iam-sdk": "workspace:*"
}
```
```bash
pnpm install
```

### 3.2 Configure (server-only env)

```bash
# apps/iam-web .env  — NOT prefixed with NEXT_PUBLIC_
IAM_BASE_URL=http://iam-service:8083
IAM_SECRET_KEY=<same value as iam-service SECRET_READ>
```

### 3.3 Use it (e.g. a route handler)

```ts
// apps/iam-web/src/app/api/flags/route.ts
import { createIamClient } from "@vtuanjsorg/iam-sdk";

const iam = createIamClient({
  baseUrl: process.env.IAM_BASE_URL!,
  secretKey: process.env.IAM_SECRET_KEY!,
});

export async function GET(req: Request) {
  const orgId = /* resolve from session/auth */ "org-1";
  const enabled = await iam.isFeatureEnabled("checkout_v2", orgId);
  const theme = await iam.getOrgConfig(orgId, "THEME"); // string | null
  return Response.json({ enabled, theme });
}
```

A module-level client is fine — it's stateless (no pooling/cache to share).

### 3.4 API reference

```ts
createIamClient({ baseUrl, secretKey, fetch? }): IamClient
```

| Method | Returns | Notes |
|---|---|---|
| `isFeatureEnabled(name, orgId)` | `Promise<boolean>` | Unknown flags resolve to `false`. |
| `getFeatureFlag(id)` | `Promise<FeatureFlag \| null>` | `null` when not found. |
| `listFeatureFlags({skip?, limit?})` | `Promise<FeatureFlag[]>` | All flags (one page). |
| `getOrgConfig(orgId, key)` | `Promise<string \| null>` | The value, or `null` when absent. |
| `listOrgConfigs(orgId, {skip?, limit?})` | `Promise<OrgConfig[]>` | Configs for one org. |

Errors throw `IamError` (`.code` is the Connect error code, e.g. `"unauthenticated"`,
`.httpStatus`). The `get*` methods translate `not_found` to `null` rather than throwing.

### 3.5 Typecheck

```bash
bazel build //libs/tssdk/iam:iam-sdk
```

---

## 4. How feature-flag evaluation works

Both `IsEnabled` (Go, local) and the server's `IsFeatureEnabled` apply the **same order**:

1. Flag not found → `false`
2. Flag soft-deleted → `false`
3. `enabled == false` (global kill-switch) → `false`
4. `orgID` is in the flag's explicit allowlist (`org_ids`) → `true`
5. `org_percentage > 0` → deterministic rollout: `fnv1a(flagID + orgID) % 100 < org_percentage`
6. Otherwise → `false`

The rollout hash is **deterministic** — the same org always gets the same answer for a given
flag — and the Go SDK's copy is pinned by a test so it can't drift from the server.

---

## 5. Troubleshooting

| Symptom | Likely cause |
|---|---|
| `unauthenticated` error / Go `Start` fails with auth error | `SecretKey` doesn't match IAM's `SECRET_READ`, or the header isn't reaching the server. |
| `unimplemented` error | Calling an endpoint the secret key isn't allowed to read (only the 6 read RPCs in the intro are permitted), or wrong base URL. |
| Go reads always `false` / empty | `Start` not called, or the initial load failed (check the `Logger` output). |
| TS throws "server-side only" | `createIamClient` was reached in browser code — move it to a route handler / server action. |
| Stale values | Expected within one `PollInterval` (Go). Lower `PollInterval` if you need faster propagation. |

---

## 6. Limitations & notes

- **Read-only.** No flag/config writes — those need an admin JWT.
- **Go** caches *all* flags and *all* orgs' configs (the latter via the `ListAllOrgConfigs`
  endpoint), so memory scales with total flags + configs. Reads are O(1) map lookups.
- **TS** does one call per read and is intentionally cache-free; pair it with your own
  request-scoped memoization if needed.
- The TS SDK talks to IAM via the Connect protocol over `fetch`+JSON directly; it does **not**
  depend on the generated `@vtuanjsorg/api-client` stubs (those are currently incomplete).
