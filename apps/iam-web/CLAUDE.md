# CLAUDE.md

Contributor guidance and architecture for `apps/iam-web`. For quickstart and ports see `README.md`.

`iam-web` is a Next.js 15 App Router admin portal for the Go `iam-service` (Connect-RPC backend) — users, organizations, roles, feature flags, org configs. It speaks Connect-RPC to the backend and renders an Ant Design admin UI. Part of the Bazel + pnpm polyglot monorepo.

## Commands

Always build/test via Bazel + Just from the repo root — never `next build` directly.

```bash
just dev iam-web            # hot-reload dev server (port 3008)
bazel build //apps/iam-web/...
bazel test //apps/iam-web/...   # includes //apps/iam-web:test (vitest)
pnpm --filter @vtuanjsorg/iam-web test   # run vitest directly (watch: test:watch)
just check                 # gazelle + build + test all (run before pushing)
```

Backend endpoint: `apps/iam-web/.env` → `NEXT_PUBLIC_API_URL=http://localhost:8083`.

## High-level

```
Browser (Next.js 15, React 19)
  └─ @connectrpc/connect-query (useQuery / useMutation)
       └─ Connect web transport (@/lib/transport, baseUrl = NEXT_PUBLIC_API_URL)
            └─ iam-service  (Connect-RPC, :8083)
```

Generated clients/types come from `@vtuanjsorg/api-client` (committed protobuf-es + connect-query stubs). The frontend never imports Go; the proto contract is the boundary.

## Directory layout

```
apps/iam-web/
  next.config.js          # standalone output, transpile workspace libs, wrapped with next-intl plugin (./src/i18n.ts)
  tsconfig.json           # extends repo base; adds @/* -> src/*; relaxes exactOptionalPropertyTypes + noUncheckedIndexedAccess
  BUILD.bazel             # Gazelle/nextjs rules: next_build -> server -> oci_image/load/push (DO NOT hand-edit)
  Dockerfile              # pnpm standalone build; placeholder NEXT_PUBLIC_* baked, swapped at runtime
  docker-entrypoint.sh    # substitutes __NEXT_PUBLIC_*__ at container start, then execs the server
  .env                    # NEXT_PUBLIC_API_URL=http://localhost:8083
  locales/{en,vi}.json    # next-intl message catalogs (en is the typed source of truth)
  global.d.ts             # IntlMessages type from locales/en.json
  src/
    i18n.ts               # getRequestConfig: validates locale, loads messages, permissive missing-key handling
    middleware.ts         # next-intl middleware (locales en/vi, default vi, localePrefix as-needed)
    navigation.ts         # createSharedPathnamesNavigation -> Link/redirect/usePathname/useRouter/locales
    lib/
      transport.ts        # makeTransport(): web transport + interceptors + defaultTimeoutMs
      interceptors.ts     # authInterceptor (bearer token) + loggingInterceptor (dev only)
      connect-error.ts    # ConnectError helpers + useConnectError() (message + auth redirect)
      auth.ts             # token storage (localStorage), JWT exp check, useAuth()
      context.tsx         # CommonProvider / useCommon() (breadcrumbs, selectedMenu, userInfo)
    test/
      setup.ts            # vitest setup: jest-dom matchers + RTL cleanup
      connect.tsx         # createMockTransport() + renderWithProviders() (connect testing)
    components/
      AppLayout/          # AntD Layout: Header (user dropdown + logout) + Sidebar (nav menu)
    app/
      api/healthz/route.ts  # k8s probe (not localized)
      [locale]/
        layout.tsx        # html/body + NextIntlClientProvider + Providers
        providers.tsx     # AntdRegistry > ConfigProvider > App > TransportProvider > QueryClientProvider > CommonProvider
        page.tsx          # redirect -> /dashboard
        (public)/         # login, forgot-password, reset-password/[code], verify/[code], resend, success
        (private)/        # dashboard, users, organizations, roles, feature-flags, org-configs (auth guard + AppLayout)
        token/            # exchange ?code -> token
        access-denied/ · [...not-found]/
```

## Stack (non-negotiable)

- Next.js 15 (App Router, `output: standalone`), React 19, TypeScript strict.
- Data: Connect-RPC via `@vtuanjsorg/api-client` + `@connectrpc/connect-query` (`useQuery`/`useMutation`) over `@tanstack/react-query`. NO axios.
- UI: Ant Design 5 only. NO Tailwind, NO SCSS, NO `wl-` classes, NO fontawesome. CSS Modules (`.module.css`) only when truly needed.
- i18n: `next-intl`, top-level `[locale]` segment (`en`, `vi`; default `vi`). Navigate with the `@/navigation` helpers (`Link`, `useRouter`, `redirect`, `usePathname`) — not `next/navigation` directly (except a server `redirect` where simplest).

## Provider composition

`src/app/[locale]/providers.tsx`, outer → inner:

1. `AntdRegistry` — SSR style extraction for AntD.
2. `ConfigProvider` + `App` — AntD theme + the `App` context that powers `message`/`notification`/`modal` statics.
3. `TransportProvider` — supplies the Connect transport to connect-query (`useState(() => makeTransport())`).
4. `QueryClientProvider` — one `QueryClient` per session.
5. `CommonProvider` — shared UI state (breadcrumbs, selected menu, current user).

## Routing & locale

A single `[locale]` dynamic segment wraps everything (next-intl). `middleware.ts` resolves the locale (`localePrefix: "as-needed"`, so `vi` has no prefix). Use `@/navigation` helpers so links keep the active locale.

Route groups:
- `(public)` — unauthenticated shell (centered card), no guard.
- `(private)` — client auth guard: checks `isAuthenticated()` on mount + pathname change, redirects to `/login?callbackUrl=...` when unauthenticated, otherwise renders `<AppLayout>`.

## Auth flow

1. A login / token-exchange flow obtains a JWT (+ refresh token) and stores it via `setToken`/`setRefreshToken` (`@/lib/auth`, `localStorage`).
2. Every Connect request passes through `authInterceptor` (`@/lib/interceptors`), which adds `Authorization: Bearer <token>` in the browser.
3. `isAuthenticated()` decodes the JWT `exp` claim; expired/absent tokens fail the guard.
4. `useAuth().logout()` clears tokens; the Header dropdown then redirects to `/login`.

## Data fetching with connect-query

- Descriptors come from per-service namespaces exported by `@vtuanjsorg/api-client`: `AuthQuery`, `UserQuery`, `OrganizationQuery`, `RoleQuery`, `FeatureFlagQuery`, `OrgConfigQuery`, `HealthQuery`. Methods are camelCase (`UserQuery.listUsers`, `AuthQuery.login`). Message types (e.g. `UserMessage`) are exported from the same package.
- `useQuery(Descriptor, inputObject)` → `{ data, isLoading, isFetching, error, refetch }`; `useMutation(Descriptor, { onSuccess, onError })` → `{ mutate, mutateAsync, isPending }`. Inputs are plain objects matching the `*_pb` request type (camelCase fields).
- After a mutation, invalidate the affected list with a **partial** key (no input) so every filter/pagination variant refreshes:

  ```ts
  const transport = useTransport();
  const queryClient = useQueryClient();
  queryClient.invalidateQueries({
    queryKey: createConnectQueryKey({ schema: UserQuery.listUsers, transport, cardinality: "finite" }),
  });
  ```

- Handle loading + error states. For RPC failures use `useConnectError()` (`@/lib/connect-error`) in `onError` — it shows a clean message (server `rawMessage`, no `[code]` prefix), ignores `Canceled`, and redirects to login on `Unauthenticated`. For success feedback use AntD `App.useApp()` `message`/`notification` (never the static `message.*`).
- Cancellation/timeouts: connect-query forwards react-query's `AbortSignal`, so unmounted/superseded queries abort automatically; the transport sets `DEFAULT_TIMEOUT_MS`. Pass a per-call `{ timeoutMs }` (via the query/mutation `callOptions`) to override. Aborted calls reject with `Code.Canceled`, timeouts with `Code.DeadlineExceeded` — both handled by `useConnectError`.
- Render proto `Timestamp` values through a `format.ts` helper (e.g. `formatTimestamp`), never raw.

## Feature route structure

Each `(private)` feature follows the same shape; grow into it as a page gets non-trivial.

- `page.tsx` is a thin `"use client"` shell — it calls one hook and renders. No data logic inline.
- `_logic/use<Feature>.ts(x)` is one cohesive hook that owns the list query, mutations (with invalidation), derived AntD column defs, and modal/drawer open state, returning a flat object the page spreads into UI. (`.tsx` when it builds JSX such as columns.)
- `_ui/` holds presentational pieces: modals, drawers, a `columns.tsx` builder (`build<X>Columns({ t, ... })`), tab bodies.
- `_logic/format.ts` holds pure formatters.
- Detail routes (`[id]/page.tsx`) unwrap params with React 19 `use(params)`, render AntD `Tabs` of `_ui/*Tab` components, and give each tab its own `_logic` hook.
- On feature/detail pages set `setBreadcrumbs` / `setSelectedMenu` from `useCommon()` inside a `useEffect`.
- Any file using hooks / AntD / state starts with `"use client"`.

## Conventions

- Imports resolve via `@/*` (→ `src/*`) or `@vtuanjsorg/*`.
- Code style: 2-space indent, semicolons, double quotes. Named exports for libs; default export for Next pages.
- Missing i18n keys are permissive (`getMessageFallback` returns the key), so use descriptive `t("...")` keys freely without editing locale JSON.

## Shared modules (created by the scaffold)

| Import | Provides |
|---|---|
| `@/lib/transport` | `makeTransport()` — Connect web transport at `NEXT_PUBLIC_API_URL`, interceptors + `DEFAULT_TIMEOUT_MS` deadline |
| `@/lib/interceptors` | `authInterceptor` (bearer token), `loggingInterceptor` (dev-only RPC timing) |
| `@/lib/connect-error` | `toConnectError`/`connectMessage`/`connectCode`/`isCode`/`isCanceled`/`isUnauthenticated`, `useConnectError()` (use in `onError`) |
| `@/lib/auth` | `getToken`/`setToken`/`clearToken`, `getRefreshToken`/`setRefreshToken`, `isAuthenticated()`, `useAuth()` |
| `@/test/connect` | `createMockTransport()` (in-memory router) + `renderWithProviders()` for testing connect-query components |
| `@/lib/context` | `CommonProvider`, `useCommon()` (breadcrumbs, selectedMenu, userInfo + setters) |
| `@/components/AppLayout` | `AppLayout` (AntD Layout: Header + Sidebar Menu) |
| `@/navigation` | locale-aware `Link`, `redirect`, `usePathname`, `useRouter`, `locales` |

## Build & deploy

- Local: `just dev iam-web` (port 3008).
- Bazel: `nextjs_standalone_build` → `nextjs_standalone_server` → `js_image_layer` → `oci_image` (`load` tag `vtuanjsorg/iam-web:local`, `push` to `docker.io/vantuan1303/iam-web`). Container listens on 3000.
- The image bakes `__NEXT_PUBLIC_*__` placeholders; `docker-entrypoint.sh` substitutes real env values at startup so one image works across environments.

## Hard rules

- Apps never import other apps — cross-app calls go through proto-defined Connect-RPC.
- TS ↔ Go cross-language imports forbidden; contracts live in `proto/`.
- Never read or edit `BUILD.bazel` by hand — Gazelle-managed. After Go import changes elsewhere, run `bazel run //:gazelle`.
