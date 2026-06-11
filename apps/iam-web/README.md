# iam-web

A Next.js 15 admin portal for the Go `iam-service` (Connect-RPC backend). It is the browser frontend for managing users, organizations, roles, feature flags and org-level configuration.

## Stack

- Next.js 15 (App Router, `output: standalone`), React 19, TypeScript (strict).
- Data layer: Connect-RPC via `@vtuanjsorg/api-client`, using `@connectrpc/connect-query` (`useQuery`/`useMutation`) on top of `@tanstack/react-query`.
- UI: Ant Design 5 (`antd`, `@ant-design/icons`, `@ant-design/nextjs-registry`, React-19 patch).
- i18n: `next-intl` with a top-level `[locale]` segment (`en`, `vi`; default `vi`).

## Ports

| Context | Port |
|---|---|
| Local dev (`pnpm dev`) | 3008 |
| Container | 3000 |
| Backend `iam-service` (Connect) | 8083 |

## Develop

All build/test goes through Bazel and Just from the repo root — never `next build` / `go build` directly.

```bash
just dev iam-web          # hot-reload dev server (port 3008)
bazel build //apps/iam-web/...
bazel test //apps/iam-web/...
just check                # gazelle + build + test all (run before pushing)
```

Set the backend endpoint in `apps/iam-web/.env`:

```
NEXT_PUBLIC_API_URL=http://localhost:8083
```

`NEXT_PUBLIC_*` values are baked as placeholders at build time and substituted at container start by `docker-entrypoint.sh`.

## Route tree

```
src/app/[locale]/
  (public)/    login · forgot-password · reset-password/[code] · verify/[code] · resend · success
  (private)/   dashboard · users · organizations · roles · feature-flags · org-configs   (auth guard + AppShell)
  token/       exchange ?code -> token
  access-denied/ · [...not-found]/
src/app/api/healthz/   k8s liveness probe (returns { status: "ok" })
```

## Auth flow

Tokens live in `localStorage` (see `@/lib/auth`). The `(private)` layout checks `isAuthenticated()` on mount and on every pathname change; unauthenticated users are redirected to `/login?callbackUrl=...`. The Connect transport (`@/lib/transport`) attaches the bearer token to every browser request via an interceptor.

See `ARCHITECTURE.md` for the full module map and `CLAUDE.md` for contributor guidance.
