# 03 — How a page loads (start to finish)

This chapter traces what happens from typing a URL to seeing a rendered screen,
including providers, the auth guard, and login. Understanding this sequence makes
the rest of the app obvious.

## The layout chain

In Next.js App Router, `layout.tsx` files **nest**. When you open `/users`, the
framework wraps the page in every layout on the path, outermost first:

```
[locale]/layout.tsx          (root: <html><body> + all providers)
  └─ (private)/layout.tsx     (auth guard + AppLayout shell)
      └─ (private)/users/page.tsx   (the actual screen)
```

A layout renders once and **persists** as you navigate between its child pages —
e.g. the sidebar in `(private)/layout.tsx` does not reload when you go from
`/users` to `/roles`. Only the inner `page.tsx` swaps. (This is the frontend
equivalent of middleware wrapping a route subtree, except it also keeps its UI
state.)

## Step 1 — The root layout and providers

`src/app/[locale]/layout.tsx` renders the `<html>`/`<body>` and mounts the
**provider stack** from `providers.tsx`. Providers are components that make some
capability available to everything nested inside them (via React **context** —
the `useContext` mechanism from chapter 01). Think of them as dependency
injection for the component tree.

From `src/app/[locale]/providers.tsx`, outer → inner:

```tsx
<AntdRegistry>                  {/* 1 */}
  <ConfigProvider theme={themeConfig}>   {/* 2 */}
    <AntdApp>                   {/* 2 */}
      <TransportProvider transport={transport}>   {/* 3 */}
        <QueryClientProvider client={queryClient}>  {/* 4 */}
          <CommonProvider>{children}</CommonProvider>  {/* 5 */}
```

1. **`AntdRegistry`** — makes Ant Design's CSS work with server-side rendering.
   Plumbing; ignore it.
2. **`ConfigProvider` + `AntdApp`** — applies the app theme, and enables AntD's
   `message`/`notification`/`modal` popups. Because of `AntdApp`, you grab those
   via `App.useApp()` inside components (not the static `message.*` import) — this
   is required and you'll see it in every hook.
3. **`TransportProvider`** — supplies the Connect-RPC **transport** (the configured
   backend client) to every `useQuery`/`useMutation` below it. Built once per
   session: `useState(() => makeTransport())`.
4. **`QueryClientProvider`** — supplies the React Query **cache** that stores all
   fetched data. One per session. (Chapter 04.)
5. **`CommonProvider`** — app-wide UI state: breadcrumbs, which sidebar item is
   selected, and the current user (`useCommon()`). See `src/lib/context.tsx`.

The `useState(() => makeTransport())` pattern means "create this exactly once and
keep it" — without it, a new transport/cache would be built on every render.

**Takeaway:** anything available "magically" inside a component (the theme, the
backend client, the query cache, the current user) comes from one of these
providers. If a hook throws "must be used within a Provider," a provider is
missing above it.

## Step 2 — The middleware and locale

Before any of that renders, `src/middleware.ts` runs (this is true server-side
middleware, like a Go HTTP middleware). It handles **i18n locale routing**:
- Default locale is `vi` and has **no** URL prefix (`/users`).
- `en` is prefixed (`/en/users`).

That's why every route lives under the `[locale]` segment and why you must use
`@/navigation`'s `Link`/`useRouter` — they preserve the active locale so links
don't break.

## Step 3 — The auth guard (`(private)/layout.tsx`)

This is the gate for the whole admin app. Here it is, essentially in full:

```tsx
export default function PrivateLayout({ children }) {
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!isAuthenticated()) {
      router.replace(`/login?callbackUrl=${encodeURIComponent(pathname)}`);
      return;
    }
    setReady(true);
  }, [pathname, router]);

  if (!ready) return <Loader fullHeight />;
  return <AppLayout>{children}</AppLayout>;
}
```

Read it as:

1. On mount **and on every pathname change** (`[pathname, ...]` dependency),
   check `isAuthenticated()`.
2. If not authenticated → redirect to `/login`, remembering where the user was
   trying to go (`callbackUrl`).
3. Until the check passes, render a spinner (`ready` is false). This prevents a
   flash of protected content.
4. Once authenticated, render the `AppLayout` shell (sidebar + header) around the
   page.

This is a **client-side** guard — it runs in the browser. It is a UX gate, not a
security boundary. **The real authorization is enforced by the backend** on every
RPC. The frontend just avoids showing screens the user can't use. Never treat the
frontend guard as the security control; the Go service is.

## Step 4 — The page renders and fetches

Now the actual `page.tsx` runs. Following the standard shape (chapter 05) it:
1. Calls its `use<Feature>()` hook, which immediately fires a `useQuery` for the
   list data.
2. While the request is in flight, the table renders in a loading state.
3. When the response arrives, the hook's state updates → the page re-renders with
   real rows.

The page also calls `usePageMeta("users", [...])` to tell the shell which sidebar
item to highlight and what breadcrumbs to show — this writes into `CommonProvider`
state, which the `AppLayout` reads.

## The auth flow in detail

Tokens live in **`localStorage`** (a small browser key-value store, persistent
across tabs and restarts). All access is centralized in `src/lib/auth.ts`, which
guards every call with `isBrowser()` so it's safe during SSR.

### Logging in (`(public)/login/page.tsx`)

1. User submits username/password. The form calls
   `useMutation(AuthQuery.directLogin)` — a normal backend RPC.
2. On success the response carries `{ token, expired, refreshToken, ...userFields }`.
   The handler stores them:
   - `setToken(res.token)` → access token (the JWT used as the bearer).
   - `setTokenExpires(res.expired)` → when it expires (ms since epoch).
   - `setRefreshToken(res.refreshToken)` → the long-lived refresh token.
   - `setUserInfo(...)` → caches the current user in `CommonProvider` +
     localStorage so the header can show their name.
3. Redirect to the original `callbackUrl` (validated to be an internal path) or
   `/dashboard`.

### Attaching the token to every request (`src/lib/interceptors.ts`)

An **interceptor** wraps every RPC — it's the connect-query equivalent of a gRPC
client interceptor / HTTP middleware. `authInterceptor`:

1. If the token is about to expire (`isTokenExpiringSoon()`, within 30s), it
   **silently refreshes** it first (`refreshAccessToken()` in `refresh-token.ts`).
   If refresh fails → force logout.
2. Reads the current token and sets `Authorization: Bearer <token>` on the
   request header.
3. After the call, if the backend returns `Unauthenticated`, it forces a logout
   and redirects to `/login?reason=session-expired`.

The transport (`src/lib/transport.ts`) wires two interceptors as an onion:
`[loggingInterceptor, authInterceptor]` — the last one is closest to the network,
so auth sets the header and logging times the whole call.

### Checking the session (`isAuthenticated`)

`isAuthenticated()` (in `auth.ts`) returns true when a token exists and its stored
expiry is still in the future. The `(private)` guard calls this; the
`authInterceptor` independently refreshes/forces-logout as needed. Two layers,
same goal: never show a logged-in UI without a usable token.

### Logging out

`useAuth().logout()` clears all tokens from localStorage and flips local state;
the header dropdown then sends the user to `/login`.

### Token exchange (`token/page.tsx`)

For SSO-style logins the user lands on `/token?code=...`; that page exchanges the
code for a token (same store-then-redirect pattern as direct login).

## Summary diagram

```
URL → middleware (locale) → [locale]/layout (providers) →
  (private)/layout (auth guard: token ok? else /login) →
    AppLayout (sidebar+header) →
      page.tsx → use<Feature>() → useQuery → backend RPC
                                   (authInterceptor adds Bearer token)
```

Next: the data layer — how those RPCs actually work.
