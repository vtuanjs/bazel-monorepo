---
paths: ["**/*-web/**/*.ts", "**/*-web/**/*.tsx"]
---

# TypeScript / React Style

Frontend is `apps/<domain>-web` (Next.js 15 App Router, React 19) + shared libs `libs/ts/{ui,api-client}` and `libs/tssdk/iam`.

## Build & checks — always via Bazel

| Task | Command |
|---|---|
| Build | `bazel build //apps/<domain>-web/...` (or `just build web`) — **never** `next build`/`pnpm build` |
| Unit/component test | `bazel test //apps/<domain>-web/...` (Vitest, jsdom) |
| Typecheck | `cd apps/<domain>-web && pnpm typecheck` (`tsc --noEmit`) |
| Lint | `cd apps/<domain>-web && pnpm lint` (`next lint`) — no separate eslint/prettier/biome config |
| Dev (HMR) | `just dev <domain>-web` |
| Browser tests | `just` Playwright recipes — runs **outside** Bazel (see `apps/<domain>-web/browser-tests/README.md`); prefer the `browser-test` skill |

TS strict mode is on via `tsconfig.base.json`; `apps/<domain>-web/tsconfig.json` intentionally relaxes `exactOptionalPropertyTypes` and `noUncheckedIndexedAccess` to `false`. Path aliases: `@/*` → `apps/<domain>-web/src/*`, `@vtuanjsorg/*` → `libs/ts/*/src`.

## Generated — never hand-edit

`libs/ts/api-client/src/gen/**` (`*_pb.ts` message types, `*_connectquery.ts` service descriptors) is committed proto output. Regenerate with `just proto` after editing `.proto` (see `proto-style.md`). Gazelle owns `BUILD.bazel` — run `bazel run //:gazelle` after import changes; never hand-edit them.

## Feature folder layout (App Router)

Routes live under `src/app/[locale]/(public|private)/<feature>/`. Per feature:

```
<feature>/
  page.tsx                  # thin "use client" shell → one hook → JSX
  _logic/use<Feature>.ts(x) # the cohesive hook: queries, mutations, handlers, UI state (.tsx only if it renders JSX)
  _logic/format.ts          # feature-only pure formatters (shared ones live in @/utils)
  _ui/columns.tsx, *.tsx    # presentational pieces (tables, modals, drawers)
  [id]/page.tsx             # detail page; unwrap async params with React 19 `use(params)`
```

- One cohesive `use<Feature>` hook per feature owns connect-query calls, mutations, column defs, and modal/dialog state; it returns a flat object the page spreads into JSX. Keep `_ui/` components presentational. Prefer extracting table columns to `_ui/columns.tsx` (some older pages still build them inline — follow the extracted pattern).

## Naming & exports

- **Components**: PascalCase files (`RegisterUserModal.tsx`), `export function` declarations (named export, not arrow, not default).
- **Hooks**: camelCase files (`useUsers.tsx` / `useOrgRoles.ts` — `.tsx` only when the hook renders JSX), named `export function useX()`.
- **Next pages/layouts**: `export default function`.
- Folder names `_logic` / `_ui` are literal.

## Data fetching — ConnectRPC via connect-query

Call the backend through `@vtuanjsorg/api-client` service namespaces + `@connectrpc/connect-query` hooks. Never hand-roll fetch/axios.

```ts
import { UserQuery } from "@vtuanjsorg/api-client";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { useQuery, useMutation, createConnectQueryKey } from "@connectrpc/connect-query";

const list = useQuery(UserQuery.listUsers, { filter, pagination });
const activate = useMutation(UserQuery.activateUser, { onSuccess, onError: handleError });
// Invalidate all filter variants with a partial key:
queryClient.invalidateQueries({
  queryKey: createConnectQueryKey({ schema: UserQuery.listUsers, transport, cardinality: "finite" }),
});
```

### Replication lag after a mutation — `useFreshOverrides`

Lists read from a lagging replica, so invalidating + refetching right after a mutation can return *pre-mutation* data. When the entity carries `updatedAt`, mask the lag with `useFreshOverrides` (`@/hooks`): it applies pending ops on top of the fetched list and drops each one as soon as the refetched list reflects it. Pass it a **memoized** list; wire the calls after each mutation:

- `remember(record)` — for **create** (response's new entity) and **update** (response's updated entity). Inserts the row if absent, overrides the stale row by `id` if present.
- `forget(id)` — for **delete**. Hides the row until the replica stops returning it.

```ts
const listed = useMemo(() => listQuery.data?.organizations ?? [], [listQuery.data]);
const { records: organizations, remember, forget } = useFreshOverrides(listed);

// create / update: remember the returned entity
const res = await updateMutation.mutateAsync(input);
if (res.organization) remember(res.organization);
await invalidateList();

// delete: tombstone the id
await deleteMutation.mutateAsync({ id });
forget(id);
await invalidateList();
```

Caveats: with server-side pagination an inserted create / hidden delete only reconciles on the page that contains (or drops) the row, and the server's `total` is not adjusted.

## UI, errors, navigation, i18n

- **UI is Ant Design 5**, with `@vtuanjsorg/ui` the shared design system on top: primitives (`StatusTag`, `ConfirmButton`, `ErrorResult`, `Loader`, `Search`), the `cn()` classname helper, and `baseTheme` + design tokens. Reach for these before hand-rolling. App-specific reusable pieces live in `@/components/common` (components) and `@/hooks` (hooks) — see the app's `CLAUDE.md` "Design system". Custom styling uses **SCSS modules** (`*.module.scss`) keyed off the token CSS variables; no Tailwind.
- **Messages/modals**: use `App.useApp()` (`const { message } = App.useApp()`), never the static `message.*` API.
- **Errors**: handle ConnectRPC errors with `useConnectError()` (`@/lib/connect-error`) — it produces a clean message and handles auth redirects. Wire it as the mutation `onError`.
- **Navigation**: import `Link`/`useRouter`/`usePathname`/`redirect` from `@/navigation` (locale-aware), **not** `next/navigation`.
- **i18n**: next-intl with `[locale]` segment (`en` default, no prefix; `vi` prefixed). Use namespaced keys (`t("Users.RegisterSuccess")`).

## Test hooks (`data-testid`)

Add `data-testid` when implementing UI so browser specs have stable selectors. Required anchors:

| Element | Example |
|---|---|
| Page root | `<div data-testid="users-page">` |
| Table / list | `<Table data-testid="users-table" …>` |
| Modal / drawer | `<Modal data-testid="register-user-modal" …>` |
| Key action buttons | `<Button data-testid="register-user-btn">` |

- Prefer `data-testid` over AntD-generated CSS classes — those change between versions.
- Name with `kebab-case` matching the feature name so specs stay self-documenting.
- For interactive elements already reachable via `getByRole` (plain `<button>`, `<input>`), `data-testid` is optional; add it only when the semantic role alone is ambiguous.
