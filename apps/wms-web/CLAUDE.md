# CLAUDE.md

Contributor guidance for `apps/wms-web`. For quickstart, ports, and the full
auth flow see `README.md`.

`wms-web` is a Next.js 15 (App Router, React 19) frontend for the WMS product.
It is an **SSO client** of `iam-web` and speaks Connect-RPC directly to
`iam-service` (auth + current user). There is no `wms-service` backend yet.
Part of the Bazel + pnpm polyglot monorepo. Stack and conventions match
`apps/iam-web` (see its `CLAUDE.md` and `.claude/rules/web-ts-style.md`).

## Commands

```bash
just dev wms-web                 # hot-reload dev server (port 3001)
bazel build //apps/wms-web/...
bazel test //apps/wms-web/...    # vitest (//apps/wms-web:test)
cd apps/wms-web && pnpm typecheck && pnpm lint
```

Endpoints: `apps/wms-web/.env` → `NEXT_PUBLIC_IAM_API_URL` (iam-service :4000),
`NEXT_PUBLIC_IAM_WEB_URL` (iam-web :3000).

## Auth flow (the one non-standard piece)

wms-web has **no login page**. It is the SSO *client*; `iam-web` is the IdP.

- `(private)` guard → `redirectToIamLogin()` (`@/lib/sso`) bounces to
  `${iamWebUrl}/login?callbackUrl=<wms-web>/callback`.
- `(public)/callback/page.tsx` is the heart: `LoginByCode(code)` → org modal →
  `ExchangeToken(accessToken, orgCode)` → `GetCurrentUser(orgId)` → dashboard.
- Token storage / refresh / transport / connect-error are **shared** with iam-web
  via `@vtuanjsorg/lib`. The app's `@/lib/*` files are thin re-export shims; this
  app's runtime values are registered once in `src/lib/web-runtime.ts` via
  `configureWeb({...})` — storage-key prefix `wms`, channel `wms-auth`, and
  `redirectToLogin: () => redirectToIamLogin()` (SSO bounce instead of a local
  login page). The refresh token is an **HttpOnly cookie** set by iam-service
  (the proto field is intentionally left empty server-side); the `authInterceptor`
  rotates it via `AuthService.generateToken({})` with `credentials: "include"`.
- `@/lib/context` instantiates the shared `createCommonContext()` with this app's
  `GetCurrentUserResponse` schema (user + org + roles), persisted under
  `wms_user_info`. Reusable hooks/components come from `@vtuanjsorg/hooks` /
  `@vtuanjsorg/components` (see iam-web `CLAUDE.md` → "Design system").

> Cross-origin: iam-service needs the wms-web origin in `CORS_ALLOWED_ORIGINS`
> and `REFRESH_COOKIE_SAMESITE=none` (see README).

## Generated clients

`@vtuanjsorg/api-client` (= `libs/tsbuf`) exports `AuthQuery`/`UserQuery` +
`*_pb` types. Never hand-edit generated stubs; regenerate with `just proto`.

## Hard rules

- Apps never import other apps — cross-app calls go through proto-defined Connect-RPC.
- Never hand-edit `BUILD.bazel` (Gazelle/nextjs-managed). Run `bazel run //:gazelle`
  after Go import changes elsewhere; this app's BUILD was scaffolded from iam-web's.
