# 08 — Glossary (backend → frontend)

A cheat sheet mapping frontend terms to backend concepts you already know. Use it
while reading code; the chapter in parentheses goes deeper.

## Core concepts

| Frontend term | What it is | Closest backend analogy |
|---|---|---|
| **Component** (01) | a function that takes props and returns UI | a handler/template that renders a response |
| **Props** (01) | read-only inputs passed parent → child | function arguments / a request struct |
| **State** (01) | a component's mutable memory that triggers re-render on change | a field you mutate, but it auto-notifies observers |
| **Hook** (01) | a `use…` function that plugs into React features | a reusable, stateful helper bound to a lifecycle |
| **Custom hook** (01) | a function bundling reusable stateful logic (`useUsers`) | extracting a usecase/service struct |
| **JSX** (01) | HTML-like syntax that compiles to function calls | a typed template language |
| **Render / re-render** (01) | React re-running a component to update the UI | recomputing a view when inputs change |
| **`useEffect`** (01) | run a side effect after render, keyed by deps | an init/lifecycle hook with dependency tracking |
| **Context / Provider** (03) | shared data injected into a subtree | dependency injection / values on `context.Context` |
| **SSR** (01) | rendering HTML on the Node server per request | your Go handler producing initial HTML |
| **Client component** (`"use client"`) (01) | code that runs in the browser | — (there's no server equivalent) |
| **Hydration** (01) | making server-rendered HTML interactive in the browser | — |

## Routing & framework

| Term | Meaning | Analogy |
|---|---|---|
| **App Router** (02) | file-based routing: folders = URLs | the filesystem *is* the route table |
| **`page.tsx`** (02) | a routable screen | an HTTP route handler |
| **`layout.tsx`** (03) | a persistent wrapper around child pages | middleware wrapping a route subtree |
| **Route group `(x)`** (02) | groups files / shares a layout without affecting the URL | grouping handlers under shared middleware |
| **`[id]`** (02) | a dynamic URL segment | `/users/{id}` path param |
| **`_logic` / `_ui`** (05) | non-route folders (underscore) for code | internal packages |
| **middleware.ts** (03) | runs server-side before render (locale routing) | HTTP middleware |
| **Next.js** | the React framework (routing, SSR, build) | a web framework like a full-stack Echo/Gin |

## Data layer

| Term | Meaning | Analogy |
|---|---|---|
| **Connect-RPC** (04) | gRPC-compatible API over browser-friendly HTTP | the protocol `iam-service` serves |
| **Transport** (04) | the configured client to the backend | a gRPC `ClientConn` |
| **Interceptor** (03) | wraps every RPC (adds auth, logs) | a gRPC client interceptor |
| **`useQuery`** (04) | hook that reads + caches a backend RPC | a cached GET call |
| **`useMutation`** (04) | hook that performs a write RPC | a POST/PUT/DELETE call |
| **React Query / QueryClient** (04) | app-wide cache of server data | a shared response cache |
| **Invalidation** (04) | mark cached data stale → refetch | cache busting |
| **`useFreshOverrides`** (04) | masks read-replica lag in lists after a write | read-your-writes shim on the client |
| **`@vtuanjsorg/api-client`** (02) | generated TS proto clients + message types | generated Go gRPC stubs |
| **`Timestamp`** (04) | proto well-known type `{seconds, nanos}` | `timestamppb.Timestamp` — format before display |
| **`bigint`** (04) | JS type for 64-bit ints | `int64` |

## UI & styling

| Term | Meaning | Analogy |
|---|---|---|
| **Ant Design (AntD)** (06) | the component library (Table, Modal, Form…) | a UI SDK / widget toolkit |
| **`@vtuanjsorg/ui`** (06) | shared, app-agnostic design-system primitives | a shared internal lib (`libs/go/...`) |
| **`@/components/common`** (06) | app-specific reusable components | app-local helpers |
| **Design token** (06) | a named design constant (spacing/color) as a CSS var | a config constant for styling |
| **SCSS Module** (06) | locally-scoped stylesheet (`*.module.scss`) | namespaced styles, no global collisions |
| **Theme (`themeConfig`)** (06) | AntD-wide colors/defaults | global style config |
| **i18n / next-intl** (06) | translation system; text via `t("Key")` | message catalogs / `golang.org/x/text` |
| **`data-testid`** (06) | stable selector hook for browser tests | a test fixture id |

## Tooling

| Term | Meaning | Analogy |
|---|---|---|
| **TypeScript** | JS + static types | Go's type system (compile-time only, erased) |
| **`package.json`** (01) | deps + scripts manifest | `go.mod` |
| **pnpm** (01) | package manager + workspace | `go mod` + workspace |
| **`node_modules/`** | installed deps | module cache (vendored) |
| **Bazel / Just** (07) | the build/test entry points | same as the Go side — always use these |
| **Gazelle** (07) | generates `BUILD.bazel` | `go mod tidy` for build files |
| **vitest** (07) | unit/component test runner | `go test` |
| **Playwright** (07) | real-browser e2e tests | integration tests against a running app |
| **`@/`** (02) | path alias for `src/` | an import prefix |
| **`Promise` / `async`/`await`** (01) | async value / suspension | a future; `await` ≈ blocking on a channel (non-blocking thread) |
| **`null` vs `undefined`** (01) | two distinct "absent" values | both ≈ `nil`, handled with `?.` and `??` |

## The five rules that prevent most mistakes

1. **Data comes from generated clients**, never raw `fetch`/axios (04).
2. **`page.tsx` is a thin shell**; logic lives in the `use<Feature>` hook (05).
3. **`useState` is for UI state**; server data lives in the query cache (04).
4. **Build/test through Bazel + Just**, never `next build`; **never** hand-edit
   `BUILD.bazel` — run `bazel run //:gazelle` (07).
5. **All user text goes through `t("...")`**, and styling through tokens/theme,
   not hard-coded values (06).
