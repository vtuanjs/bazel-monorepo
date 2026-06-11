# Architecture — iam-web

`iam-web` is the browser admin portal for the Go `iam-service`. It speaks Connect-RPC to the backend and renders an Ant Design admin UI.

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
      transport.ts        # makeTransport() + auth-header interceptor
      auth.ts             # token storage (localStorage), JWT exp check, useAuth()
      context.tsx         # CommonProvider / useCommon() (breadcrumbs, selectedMenu, userInfo)
    components/
      AppShell/           # AntD Layout: Header (user dropdown + logout) + Sidebar (nav menu)
    app/
      api/healthz/route.ts  # k8s probe (not localized)
      [locale]/
        layout.tsx        # html/body + NextIntlClientProvider + Providers
        providers.tsx     # AntdRegistry > ConfigProvider > App > TransportProvider > QueryClientProvider > CommonProvider
        page.tsx          # redirect -> /dashboard
        (public)/         # login, forgot-password, reset-password/[code], verify/[code], resend, success
        (private)/        # dashboard, users, organizations, roles, feature-flags, org-configs (auth guard + AppShell)
        token/            # exchange ?code -> token
        access-denied/ · [...not-found]/
```

## Provider composition

`src/app/[locale]/providers.tsx`, outer -> inner:

1. `AntdRegistry` — SSR style extraction for AntD.
2. `ConfigProvider` + `App` — AntD theme + the `App` context that powers `message`/`notification`/`modal` statics.
3. `TransportProvider` — supplies the Connect transport to connect-query (`useState(() => makeTransport())`).
4. `QueryClientProvider` — one `QueryClient` per session.
5. `CommonProvider` — shared UI state (breadcrumbs, selected menu, current user).

## Routing & locale

A single `[locale]` dynamic segment wraps everything (next-intl). `middleware.ts` resolves the locale (`localePrefix: "as-needed"`, so `vi` has no prefix). Use `@/navigation` helpers so links keep the active locale.

Route groups:
- `(public)` — unauthenticated shell (centered card), no guard.
- `(private)` — client auth guard: checks `isAuthenticated()` on mount + pathname change, redirects to `/login?callbackUrl=...` when unauthenticated, otherwise renders `<AppShell>`.

## Auth flow

1. A login / token-exchange flow obtains a JWT (+ refresh token) and stores it via `setToken`/`setRefreshToken` (`@/lib/auth`, `localStorage`).
2. Every Connect request passes through `authInterceptor` in `@/lib/transport`, which adds `Authorization: Bearer <token>` in the browser.
3. `isAuthenticated()` decodes the JWT `exp` claim; expired/absent tokens fail the guard.
4. `useAuth().logout()` clears tokens; the Header dropdown then redirects to `/login`.

## Build & deploy

- Local: `just dev iam-web` (port 3008).
- Bazel: `nextjs_standalone_build` -> `nextjs_standalone_server` -> `js_image_layer` -> `oci_image` (`load` tag `vtuanjsorg/iam-web:local`, `push` to `docker.io/vantuan1303/iam-web`). Container listens on 3000.
- The image bakes `__NEXT_PUBLIC_*__` placeholders; `docker-entrypoint.sh` substitutes real env values at startup so one image works across environments.
