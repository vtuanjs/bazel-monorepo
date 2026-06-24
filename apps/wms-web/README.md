# wms-web

Next.js 15 App Router frontend for the WMS product. It is an **SSO client** of
`iam-web` (the identity provider) and talks Connect-RPC directly to
`iam-service` for auth and the current user. There is no `wms-service` yet.

## Ports

| Service | Port |
|---|---|
| wms-web (dev) | 3001 |
| iam-web (SSO login) | 3000 |
| iam-service (Connect-RPC) | 4000 |

## Quickstart

```bash
just deps                 # infra: Postgres, Redis, NATS
just dev iam-service      # the Connect-RPC backend (:4000)
just dev iam-web          # the SSO identity provider (:3000)
just dev wms-web          # this app (:3001)
```

Open `http://localhost:3001` → you are bounced to iam-web's login. Sign in with
the seeded `internal.admin@vtuan.js` / `123456`, pick an org, and you land on the
wms-web dashboard.

## Auth flow (SSO client)

1. The `(private)` guard sends an unauthenticated visitor to
   `${NEXT_PUBLIC_IAM_WEB_URL}/login?callbackUrl=<wms-web>/callback`.
2. iam-web authenticates the user and redirects to `/callback?code=<one-time>`.
3. `/callback` calls `AuthService.LoginByCode({code})` → user + orgs + an HttpOnly
   refresh cookie (set by iam-service, scoped to the `GenerateToken` path).
4. The user picks an org (modal; auto-selected when there's only one) →
   `AuthService.ExchangeToken({accessToken, orgCode})` mints an **org-scoped**
   session and rotates the refresh cookie.
5. `UserService.GetCurrentUser({orgId})` loads the profile; it's persisted to
   localStorage so the UI re-hydrates on reload.
6. On access-token expiry the `authInterceptor` silently calls
   `AuthService.GenerateToken({})` — the refresh cookie rides along (transports
   use `credentials: "include"`) and the rotated cookie comes back as Set-Cookie.

The access token is in-memory only (optionally mirrored to localStorage via
`NEXT_PUBLIC_PERSIST_ACCESS_TOKEN`); the refresh token never reaches JS.

### Cross-origin requirements (iam-service)

wms-web's origin differs from iam-service's, so for the refresh cookie to be
stored and sent the backend must run with:

- `CORS_ALLOWED_ORIGINS` including the wms-web origin (credentialed CORS), and
- `REFRESH_COOKIE_SAMESITE=none` (the cookie is always `Secure`; browsers accept
  Secure cookies on `http://localhost`).

This is the same configuration the existing iam-web → iam-service flow needs.

## Env

`apps/wms-web/.env`:

- `NEXT_PUBLIC_IAM_API_URL=http://localhost:4000` — iam-service Connect-RPC.
- `NEXT_PUBLIC_IAM_WEB_URL=http://localhost:3000` — iam-web login origin.
- `NEXT_PUBLIC_PERSIST_ACCESS_TOKEN=true` — mirror the access token (dev aid).

## Commands

```bash
just dev wms-web
bazel build //apps/wms-web/...
bazel test //apps/wms-web/...
cd apps/wms-web && pnpm typecheck && pnpm lint
```
