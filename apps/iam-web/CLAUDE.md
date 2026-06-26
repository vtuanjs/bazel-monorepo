# CLAUDE.md

Contributor guidance and architecture for `apps/iam-web`. For quickstart and ports see `README.md`.

`iam-web` is a Next.js 15 App Router admin portal for the Go `iam-service` (Connect-RPC backend) — users, organizations, roles, feature flags, org configs. It speaks Connect-RPC to the backend and renders an Ant Design admin UI. Part of the Bazel + pnpm polyglot monorepo.

## Commands

Always build/test via Bazel + Just from the repo root — never `next build` directly.

```bash
just dev iam-web            # hot-reload dev server (port 3000)
bazel build //apps/iam-web/...
bazel test //apps/iam-web/...   # includes //apps/iam-web:test (vitest)
pnpm --filter @vtuanjsorg/iam-web test   # run vitest directly (watch: test:watch)
just check                 # gazelle + build + test all (run before pushing)
```

Backend endpoint: `apps/iam-web/.env` → `NEXT_PUBLIC_API_URL=http://localhost:4000`.

## High-level

```
Browser (Next.js 15, React 19)
  └─ @connectrpc/connect-query (useQuery / useMutation)
       └─ Connect web transport (@/lib/transport, baseUrl = NEXT_PUBLIC_API_URL)
            └─ iam-service  (Connect-RPC, :4000)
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
  .env                    # NEXT_PUBLIC_API_URL=http://localhost:4000
  locales/{en,vi}.json    # next-intl message catalogs (en is the typed source of truth)
  global.d.ts             # IntlMessages type from locales/en.json
  src/
    i18n.ts               # getRequestConfig: validates locale, loads messages, permissive missing-key handling
    middleware.ts         # next-intl middleware (locales en/vi, default en, localePrefix as-needed)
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
    styles/
      globals.scss        # imported once in [locale]/layout.tsx; @use's tokens + base resets
      tokens.scss         # :root CSS custom properties (mirror of @vtuanjsorg/ui theme tokens)
      css-modules.d.ts    # ambient types so `tsc` resolves *.module.scss imports
    theme/
      themeConfig.ts      # app AntD theme = baseTheme (@vtuanjsorg/ui) + overrides
    utils/
      format.ts           # formatTimestamp(Timestamp) + formatUnixSeconds(bigint)
    hooks/                # app-specific reusable hooks (see "Design system")
      usePageMeta.ts      # sets selectedMenu + breadcrumbs for a page
      useFormModal.ts     # create/edit modal: open/editing state + AntD Form wiring
      useListPageState.ts # page/pageSize pagination state for list tables
    components/
      AppLayout/          # the app shell: Header + Sidebar + Layout (styles.module.scss)
      common/             # app-specific reusable components (see "Design system")
        PageCard/         # standard list/detail card: title + right-aligned action
        FilterForm.tsx    # inline filter bar (search / reset / reload)
        TableWithError.tsx   # AntD Table preceded by an error Alert
        buildActionColumn.tsx # edit/delete actions column (uses ui ConfirmButton)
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
- UI: Ant Design 5. NO Tailwind, NO `wl-` utility classes, NO fontawesome. Custom styling is done with **SCSS Modules** (`*.module.scss`) keyed off the design tokens (CSS variables) — see "Design system" below. Theme lives in `src/theme/themeConfig.ts` (extends the shared `baseTheme` from `@vtuanjsorg/ui`), not inline `ConfigProvider` tokens.
- i18n: `next-intl`, top-level `[locale]` segment (`en`, `vi`; default `en`). Navigate with the `@/navigation` helpers (`Link`, `useRouter`, `redirect`, `usePathname`) — not `next/navigation` directly (except a server `redirect` where simplest).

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

1. A login / token-exchange flow returns a short-lived **access token** (kept in memory via `setToken`, `@/lib/auth`) plus a **refresh token** the server sets as an **HttpOnly cookie** (`iam_refresh_token`). JS never sees the refresh token; only its expiry is mirrored to `localStorage` (`setSessionExpires`) to drive the route guard.
2. Every Connect request passes through `authInterceptor` (`@/lib/interceptors`), which adds `Authorization: Bearer <token>`. When the access token is missing (e.g. after a reload — it's memory-only) or expiring **and** `hasValidSession()` is true, it first mints a fresh one via `refreshAccessToken()`, which calls `AuthService.generateToken({})` — the refresh cookie rides along (transports use `credentials: "include"`) and the rotated cookie comes back as `Set-Cookie`.
3. `isAuthenticated()` is true while the in-memory access token is unexpired, or `hasValidSession()` (the mirrored refresh expiry) still holds.
4. Logout calls `AuthService.logout` (clears the cookie server-side) then `useAuth().logout()` clears local state and redirects to `/login`.

> Cross-origin note: the web app and API are on different origins, so the cookie is `SameSite=None; Secure`, and the API must allow the web origin via `CORS_ALLOWED_ORIGINS` with credentials.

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
- Shared formatters live in `@/utils/format` (`formatTimestamp`, `formatUnixSeconds`); add feature-only pure helpers under `_logic/`.
- Detail routes (`[id]/page.tsx`) unwrap params with React 19 `use(params)`, render AntD `Tabs` of `_ui/*Tab` components, and give each tab its own `_logic` hook.
- On feature/detail pages call `usePageMeta(menuKey, [{ title }])` (from `@/hooks`) to set the selected menu + breadcrumbs — don't hand-roll the `useCommon()` effect.
- Any file using hooks / AntD / state starts with `"use client"`.

## Conventions

- Imports resolve via `@/*` (→ `src/*`) or `@vtuanjsorg/*`.
- Code style: 2-space indent, semicolons, double quotes. Named exports for libs; default export for Next pages.
- Missing i18n keys are permissive (`getMessageFallback` returns the key), so use descriptive `t("...")` keys freely without editing locale JSON.

## Design system

Reusable UI is split by boundary — generic primitives + shared web runtime in `libs/ts/*`, app-specific pieces in the app. The shared logic is deduplicated with `wms-web` and lives in three workspace packages consumed via the app's re-export shims:

- **`@vtuanjsorg/lib`** (`libs/ts/lib`) — the shared web runtime: token storage (`auth`), cross-tab logout (`auth-channel`), `refresh-token`, Connect `transport` + `interceptors`, `connect-error` helpers + `useConnectError()`, and `createCommonContext()` (the generic Common provider + `usePageMeta`). It can't import an app's `@/config`, so each app registers its values once via `configureWeb({...})` in `src/lib/web-runtime.ts` (storage-key prefix, channel name, `redirectToLogin`, etc.), read back lazily by the shared code. The app's `@/lib/*` files are thin shims that `import "./web-runtime"` then re-export from `@vtuanjsorg/lib`; `@/lib/context` instantiates `createCommonContext` with this app's user schema (`UserMessage`). The lib owns its own vitest suite (`bazel test //libs/ts/lib:test`).
- **`@vtuanjsorg/hooks`** (`libs/ts/hooks`) — app-agnostic hooks: `useFormModal`, `useListPageState`. (`usePageMeta` ships from `@/lib/context`; `useFreshOverrides` stays app-local — it depends on an app-local highlight style.)
- **`@vtuanjsorg/components`** (`libs/ts/components`) — app-agnostic presentational components: `PageCard`, `BaseTable`, `FilterForm`, `buildActionColumn`, `EntityFormModal`. Leaf package (antd / `@ant-design/icons` / `next-intl` / react only — no `@vtuanjsorg/ui` import, so its action column inlines the Popconfirm rather than reusing `ConfirmButton`). All three ship raw `.ts` as a `js_library` (like `api-client`); the apps' Next build + vitest transpile the source and `pnpm typecheck` type-checks it — there is no Bazel `tsc` step for them.
- **`@vtuanjsorg/ui`** (`libs/ts/ui`) — generic, app-agnostic primitives that wrap AntD, plus the shared theme. `baseTheme` + design tokens (`colors`/`radius`/`spacing`/`layout`), and components: `StatusTag` (semantic tone → Tag color), `ConfirmButton` (Button + Popconfirm), `ErrorResult` (Result from a thrown error), `Loader` (centered Spin), `Search` (debounced input), and the `cn()` classnames helper. Reach for these before hand-rolling a Tag/Popconfirm/Result/Spin. Keep it app-agnostic: nothing here may import from the app (`@/…`) or from `next-intl`.
- **`@/components/common`** (`apps/iam-web/src/components/common`) — app-specific reusable **components**: `PageCard` (list/detail card: title + right-aligned action), `FilterForm` (inline search/reset/reload bar), `TableWithError` (Table preceded by an error Alert), and `buildActionColumn` (edit/delete actions column built on the ui `ConfirmButton`). These may use `next-intl` and app context.
- **`@/hooks`** (`apps/iam-web/src/hooks`) — app-specific reusable **hooks**: `usePageMeta(menuKey, breadcrumbs)` (sets selected menu + breadcrumbs, replacing the per-page `setSelectedMenu`/`setBreadcrumbs` effect), `useFormModal` (create/edit modal state + AntD `Form`), `useListPageState` (table pagination state).
- **`@/components/AppLayout`** (`apps/iam-web/src/components/AppLayout`) — the single app shell (`Header` + `Sidebar` + `Layout`), consumed only by the `(private)` layout. Not a reusable building block.

**Boundary:** components come from `@/components/common`, hooks from `@/hooks` — don't re-export one through the other's barrel.

Styling rules:
- Tokens are defined once in `@vtuanjsorg/ui` (`theme/tokens.ts`, JS) and mirrored as CSS variables in `src/styles/tokens.scss`. Keep the two in sync. Color tokens are concrete hex (AntD derives palettes from them); other values may be CSS vars.
- Custom styles go in a co-located `styles.module.scss` and reference the CSS variables (`var(--space-lg)`, `var(--color-border)`), never hard-coded hex.
- `src/styles/globals.scss` is imported exactly once (in `[locale]/layout.tsx`).

**`libs/ts/ui` Bazel gotchas** (its `BUILD.bazel` is hand-maintained, not Gazelle-managed — edit it directly when adding deps):
- Any npm package a component imports (e.g. `antd`, `@ant-design/icons`) must be added to both the package's `package.json` (as a peer/dev dep) and the `ts_project` `deps` in `BUILD.bazel`, and the inline tsconfig needs `"lib": ["ES2022","DOM","DOM.Iterable"]`.
- The swc transpiler emits **classic** JSX, so every `.tsx` must `import * as React from "react"` or it fails at prerender with `ReferenceError: React is not defined`.

## Shared modules (created by the scaffold)

| Import | Provides |
|---|---|
| `@vtuanjsorg/ui` | Design-system primitives + `baseTheme` + tokens + `cn()` (see "Design system") |
| `@/theme/themeConfig` | `themeConfig` — the app AntD theme (consumed by `ConfigProvider`) |
| `@/utils/format` | `formatTimestamp(Timestamp)`, `formatUnixSeconds(bigint)` |
| `@/components/common` | `PageCard`, `FilterForm`, `TableWithError`, `buildActionColumn` |
| `@/hooks` | `usePageMeta()`, `useFormModal()`, `useListPageState()` |
| `@/components/AppLayout` | `AppLayout` — the `(private)` app shell (Header + Sidebar) |
| `@/lib/transport` | `makeTransport()` — Connect web transport at `NEXT_PUBLIC_API_URL`, interceptors + `DEFAULT_TIMEOUT_MS` deadline |
| `@/lib/interceptors` | `authInterceptor` (bearer token), `loggingInterceptor` (dev-only RPC timing) |
| `@/lib/connect-error` | `toConnectError`/`connectMessage`/`connectCode`/`isCode`/`isCanceled`/`isUnauthenticated`, `useConnectError()` (use in `onError`) |
| `@/lib/auth` | `getToken`/`setToken` (in-memory access token), `setSessionExpires`/`hasValidSession` (refresh-cookie expiry mirror), `clearToken`, `isAuthenticated()`, `useAuth()` |
| `@/test/connect` | `createMockTransport()` (in-memory router) + `renderWithProviders()` for testing connect-query components |
| `@/lib/context` | `CommonProvider`, `useCommon()` (breadcrumbs, selectedMenu, userInfo + setters) |
| `@/navigation` | locale-aware `Link`, `redirect`, `usePathname`, `useRouter`, `locales` |

## Build & deploy

- Local: `just dev iam-web` (port 3000).
- Bazel: `nextjs_standalone_build` → `nextjs_standalone_server` → `js_image_layer` → `oci_image` (`load` tag `vtuanjsorg/iam-web:local`, `push` to `docker.io/vantuan1303/iam-web`). Container listens on 3000.
- The image bakes `__NEXT_PUBLIC_*__` placeholders; `docker-entrypoint.sh` substitutes real env values at startup so one image works across environments.

## Hard rules

- Apps never import other apps — cross-app calls go through proto-defined Connect-RPC.
- TS ↔ Go cross-language imports forbidden; contracts live in `proto/`.
- Never read or edit `BUILD.bazel` by hand — Gazelle-managed. After Go import changes elsewhere, run `bazel run //:gazelle`.

## Known issues

Non-obvious traps and their fixes live in [`KNOWING_ISSUE.md`](./KNOWING_ISSUE.md). Read it before debugging weird AntD/form behaviour. Currently documented:

- **AntD `Form.List` comes up empty on edit when conditionally mounted** — `setFieldsValue`/`initialValues` lose a race against a state-gated `{cond && <Form.List/>}`. Fix: manage the array in `useState`, or mount the list unconditionally and hide it with CSS. (See `_ui/FieldFormModal.tsx`.)
