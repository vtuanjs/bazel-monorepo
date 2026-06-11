# CLAUDE.md

Guidance for Claude Code when working in `apps/iam-web`.

## Overview

`iam-web` is a Next.js 15 App Router admin portal for the Go `iam-service` (Connect-RPC backend). It manages users, organizations, roles, feature flags and org configs. Part of the Bazel + pnpm polyglot monorepo.

## Commands

Always build/test via Bazel + Just from the repo root — never `next build` directly.

```bash
just dev iam-web                 # hot-reload dev server (port 3008)
bazel build //apps/iam-web/...
bazel test //apps/iam-web/...
just check                       # gazelle + build + test all (run before pushing)
```

Backend endpoint: `apps/iam-web/.env` -> `NEXT_PUBLIC_API_URL=http://localhost:8083`.

## Stack (non-negotiable)

- Next.js 15 (App Router, `output: standalone`), React 19, TypeScript strict.
- Data: Connect-RPC via `@vtuanjsorg/api-client` + `@connectrpc/connect-query` (`useQuery`/`useMutation`) over `@tanstack/react-query`. NO axios.
- UI: Ant Design 5 only. NO Tailwind, NO SCSS, NO `wl-` classes, NO fontawesome. CSS Modules (`.module.css`) only when truly needed.
- i18n: `next-intl`, top-level `[locale]` segment (`en`, `vi`; default `vi`). Navigate with the helpers from `@/navigation` (`Link`, `useRouter`, `redirect`, `usePathname`) — not `next/navigation` directly (except a server `redirect` where simplest).

## Conventions

- Any file using hooks / AntD / state starts with `"use client"`.
- Per private feature route: `page.tsx` is a thin client shell; colocate hooks in `_logic/` and components in `_ui/` as the page grows.
- connect-query: `useQuery(Descriptor, inputObject)` -> `{ data, isLoading, error }`; `useMutation(Descriptor)` -> `{ mutate, mutateAsync, isPending }`. Request inputs are plain objects matching the `*_pb` request type (camelCase fields). After a mutation, invalidate the relevant query (`useQueryClient` + `createConnectQueryKey`) or refetch.
- Descriptors come from the exported namespaces: `AuthQuery`, `UserQuery`, `OrganizationQuery`, `RoleQuery`, `FeatureFlagQuery`, `OrgConfigQuery`, `HealthQuery`. Methods are camelCase (e.g. `UserQuery.listUsers`, `AuthQuery.login`). Message types (e.g. `UserMessage`) are exported from `@vtuanjsorg/api-client` too.
- Handle loading + error states. Use AntD `App` `message`/`notification` for action feedback.
- Imports resolve via `@/*` (-> `src/*`) or `@vtuanjsorg/*`.
- Code style: 2-space indent, semicolons, double quotes. Named exports for libs; default export for Next pages.
- Missing i18n keys are permissive (the scaffold's `getMessageFallback` returns the key), so you may freely use descriptive `t("...")` keys without editing locale JSON.

## Shared modules (created by the scaffold)

| Import | Provides |
|---|---|
| `@/lib/transport` | `makeTransport()` — Connect web transport at `NEXT_PUBLIC_API_URL` with an auth-header interceptor |
| `@/lib/auth` | `getToken`/`setToken`/`clearToken`, `getRefreshToken`/`setRefreshToken`, `isAuthenticated()`, `useAuth()` |
| `@/lib/context` | `CommonProvider`, `useCommon()` (breadcrumbs, selectedMenu, userInfo + setters) |
| `@/components/AppShell` | `AppShell` (AntD Layout: Header + Sidebar Menu) |
| `@/navigation` | locale-aware `Link`, `redirect`, `usePathname`, `useRouter`, `locales` |

## Hard rules

- Apps never import other apps — cross-app calls go through proto-defined Connect-RPC.
- TS <-> Go cross-language imports forbidden; contracts live in `proto/`.
- Never read or edit `BUILD.bazel` by hand — Gazelle-managed. After Go import changes elsewhere, run `bazel run //:gazelle`.
