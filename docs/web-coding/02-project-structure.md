# 02 — Project structure

A guided tour of `apps/iam-web/`. Read this with the tree open in your editor.
The goal: when you need to change something, you know which file to open.

## Top level

```
apps/iam-web/
  package.json        # deps + scripts (≈ go.mod). We don't run these directly; Bazel does.
  next.config.js      # Next.js config: standalone output, transpile workspace libs, next-intl plugin
  tsconfig.json       # TypeScript config. Defines path aliases @/* -> src/* and @vtuanjsorg/* -> libs/ts/*
  BUILD.bazel         # Gazelle-managed build rules. NEVER hand-edit. (See chapter 07.)
  Dockerfile          # production image build
  docker-entrypoint.sh# swaps NEXT_PUBLIC_* placeholders for real env values at container start
  .env                # NEXT_PUBLIC_API_URL=http://localhost:6000  (the backend endpoint)
  locales/{en,vi}.json# translation catalogs (en is the typed source of truth)
  global.d.ts         # makes translation keys type-checked against locales/en.json
  public/             # static assets served as-is (images, favicon)
  browser-tests/      # Playwright end-to-end tests (real browser; runs outside Bazel)
  src/                # all the application code  ← you live here
```

Two things to internalize:

- **`@/` means `src/`.** An import `from "@/lib/auth"` is `src/lib/auth.ts`.
  `@vtuanjsorg/ui` and `@vtuanjsorg/api-client` are the shared libs in `libs/ts/`.
  These aliases are defined in `tsconfig.json`.
- **`NEXT_PUBLIC_*`** env vars are the *only* env vars the browser can see. They're
  baked at build time. Everything else stays server-side. The funky placeholder
  substitution in `docker-entrypoint.sh` exists so one Docker image works in
  staging and prod without rebuilding.

## `src/` — the map

### Routing & framework wiring (top of `src/`)

```
src/
  middleware.ts   # runs on every request before rendering; here it does next-intl locale routing
  navigation.ts   # locale-aware Link / useRouter / usePathname / redirect — IMPORT THESE, not next/navigation
  i18n.ts         # loads the right locale's messages for each request
```

**Rule:** for navigation always import from `@/navigation`, never from
`next/navigation`. The `@/navigation` versions keep the active locale (`/en/...`
vs `/...`) correct automatically.

### `src/app/` — the routes (this is where pages live)

Next.js uses **file-based routing** (App Router): the folder structure under
`src/app/` *is* the URL structure. This replaces a router config file — the
filesystem is the route table.

```
src/app/
  api/healthz/route.ts        # GET /api/healthz  → k8s liveness probe (a real HTTP handler, not a page)
  [locale]/                   # dynamic segment: matches "en" or "vi". Everything is under a locale.
    layout.tsx                # ROOT layout: <html><body>, providers, fonts. Wraps every page.
    providers.tsx             # the provider stack (see chapter 03)
    page.tsx                  # the route "/" → redirects to /dashboard
    (public)/                 # ROUTE GROUP: login, forgot-password, etc. No auth. Centered card layout.
      layout.tsx              #   the public shell
      login/page.tsx          #   /login
      forgot-password/page.tsx
      reset-password/[code]/page.tsx   # [code] is a URL parameter
      verify/[code]/page.tsx
      resend/page.tsx
      success/page.tsx
    (private)/                # ROUTE GROUP: the actual admin app. Auth guard + AppLayout shell.
      layout.tsx              #   the auth guard (chapter 03)
      dashboard/page.tsx
      users/                  #   a FEATURE folder (chapter 05) → /users
      organizations/          #   → /organizations  (+ [orgId]/ detail page)
      roles/page.tsx
      feature-flags/
      configs/                #   → /configs  (+ [id]/ detail page)
    token/page.tsx            # /token?code=... → exchanges a code for a token (SSO-style login)
    access-denied/page.tsx
    [...not-found]/page.tsx   # catch-all 404
```

Key naming conventions to decode the tree:

| Pattern | Meaning | Backend analogy |
|---|---|---|
| `page.tsx` | a routable screen at this path | an HTTP route handler |
| `layout.tsx` | a wrapper around all child pages (persists across navigation) | middleware that wraps a route subtree |
| `[id]` / `[code]` | a **dynamic** path segment (a variable) | `/users/{id}` path param |
| `[...not-found]` | a **catch-all** segment | wildcard route |
| `(public)` `(private)` | a **route group**: organizes files and shares a layout **without** adding to the URL | grouping handlers under shared middleware |
| `_logic` / `_ui` | underscore = **not a route**, just a normal folder for code | a package that isn't a handler |

So `(private)/users/page.tsx` serves the URL `/users` (the `(private)` group adds
nothing to the path) but only after passing the auth guard in
`(private)/layout.tsx`.

### `src/lib/` — the plumbing (no UI)

These are the cross-cutting infrastructure modules. You'll touch them rarely but
must understand them.

```
src/lib/
  transport.ts      # makeTransport(): builds the Connect-RPC client pointed at the backend
  interceptors.ts   # authInterceptor (adds the bearer token), loggingInterceptor (dev RPC logs)
  connect-error.ts  # turns RPC errors into clean messages; useConnectError() for onError handlers
  auth.ts           # in-memory access token + localStorage session-expiry mirror, isAuthenticated(), useAuth()
  refresh-token.ts  # silent access-token mint from the HttpOnly refresh cookie (single-use, lock-serialized)
  context.tsx       # CommonProvider / useCommon(): shared UI state (breadcrumbs, current menu, user)
  i18n-types.ts     # the AppTranslations type for the t() function
```

Mental model: `src/lib/` is the frontend's "infrastructure layer" — the
equivalent of your `libs/go/{auth,api,database}`. It has no screens.

### `src/hooks/` — reusable stateful logic

App-specific custom hooks shared across features:

```
src/hooks/
  usePageMeta.ts        # set the highlighted sidebar item + breadcrumbs for a page
  useListPageState.ts   # page/pageSize state for a paginated table
  useFormModal.ts       # open/close + AntD Form wiring for a create/edit modal
  useFreshOverrides.ts  # masks read-replica lag in lists (chapter 04) + freshRowClassName
  index.ts              # barrel: re-exports the above so you can `import { ... } from "@/hooks"`
```

### `src/components/` — reusable UI

```
src/components/
  AppLayout/            # the app shell for (private): Header + Sidebar + content area
  common/               # app-specific reusable components:
    PageCard/           #   a card with a title and a right-aligned action button (every list page uses it)
    FilterForm.tsx      #   the inline search/reset/reload bar above tables
    TableWithError.tsx  #   an AntD Table that shows an error Alert when the query fails
    buildActionColumn.tsx # builds the edit/delete actions column for a table
    index.ts            #   barrel export
```

There's a deliberate boundary (see chapter 06): **generic** primitives live in the
shared lib `@vtuanjsorg/ui` (`libs/ts/ui`); **app-specific** reusable components
live here in `@/components/common`; reusable **hooks** live in `@/hooks`. Don't
mix them.

### `src/styles/`, `src/theme/`, `src/utils/`, `src/test/`

```
src/styles/
  globals.scss        # imported ONCE in the root layout; base resets
  tokens.scss         # CSS variables (spacing, colors) — mirror of the @vtuanjsorg/ui tokens
  freshRow.module.scss# the highlight style for freshly-mutated rows
  *.d.ts              # type declarations so TS understands .module.scss imports
src/theme/
  themeConfig.ts      # the Ant Design theme object (extends the shared baseTheme)
src/utils/
  format.ts           # formatTimestamp(), formatUnixSeconds() — render proto Timestamps as strings
  index.ts            # barrel
src/test/
  setup.ts            # vitest test setup
  connect.tsx         # test helpers: a mock transport + renderWithProviders()
  health.test.tsx     # example test
```

## The shared libraries (outside this app)

Two packages are imported constantly but live in `libs/ts/`:

- **`@vtuanjsorg/api-client`** (`libs/ts/api-client`) — the **generated** TypeScript
  proto clients and message types. This is the typed SDK for the backend:
  `UserQuery`, `UserMessage`, etc. **Generated — never hand-edit.** Regenerated by
  `just proto` when a `.proto` changes. This is the direct analog of the Go
  generated stubs.
- **`@vtuanjsorg/ui`** (`libs/ts/ui`) — the shared **design system**: generic
  AntD-wrapping primitives (`StatusTag`, `ConfirmButton`, `Loader`, `Search`,
  `ErrorResult`), the `cn()` classname helper, and the base theme/tokens. It is
  app-agnostic: it must never import from `@/…` or use translations.

## How to find things — quick index

| I want to… | Open |
|---|---|
| Change what a screen shows | `src/app/[locale]/(private)/<feature>/page.tsx` + its `_logic/` hook |
| Change a table's columns | that feature's `_ui/columns.tsx` |
| Change a create/edit form | that feature's `_ui/*Modal.tsx` |
| Change how data is fetched/mutated | that feature's `_logic/use<Feature>.ts(x)` |
| Add/change a backend call | the generated `@vtuanjsorg/api-client` (regenerate protos first) |
| Change auth / token handling | `src/lib/auth.ts`, `src/lib/interceptors.ts` |
| Change the sidebar/header | `src/components/AppLayout/` |
| Change the theme/colors | `src/theme/themeConfig.ts` + `src/styles/tokens.scss` |
| Add/translate UI text | `locales/en.json` and `locales/vi.json` |

Next: how a page actually loads, start to finish.
