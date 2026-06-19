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
- Default locale is `en` and has **no** URL prefix (`/users`).
- `vi` is prefixed (`/vi/users`).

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

There are **two** tokens, and where each one lives is a deliberate security
decision — not an implementation detail. All client-side access is centralized in
`src/lib/auth.ts`, which guards every call with `isBrowser()` so it's safe during
SSR.

| Token | Lifetime | Where it lives | Readable from JS? |
|---|---|---|---|
| **Access token** (the bearer JWT) | minutes | **in memory** (a module variable in `auth.ts`) | yes (this tab only) |
| **Refresh token** (mints new access tokens) | days | **HttpOnly cookie** (`iam_refresh_token`), set by the server | **no — never** |

We deliberately keep **neither token in `localStorage`**. The only auth-related
thing in `localStorage` is a non-sensitive timestamp: `iam_session_expires`, a
mirror of the refresh cookie's expiry.

### Why this layout — the threat it defends against

The attack to design against is **XSS**: if a malicious script runs on the page
(a bad dependency, a stored-XSS payload in some user field), it runs with full
access to `localStorage` and to any in-memory JS value. Token storage is about
**limiting the blast radius** when that happens.

- **Refresh token in an HttpOnly cookie.** `HttpOnly` means the cookie is invisible
  to JavaScript — `document.cookie` can't read it. So even a script that fully owns
  the page **cannot exfiltrate the long-lived refresh token**. The browser still
  attaches it automatically to the refresh call (the transports use
  `credentials: "include"`). This is the single most important property: the token
  that can mint new sessions for *days* never touches JS. (It's also
  `Secure; SameSite=None` because the web app and API are on different origins —
  see the cross-origin note below.)
- **Access token in memory only.** Were it in `localStorage`, an injected script
  could read it with one line and replay it until expiry. Keeping it in a plain
  module variable means it's gone on reload and not sitting in a store that XSS
  trivially dumps. It's short-lived anyway (minutes), so the window of a stolen
  access token is small — and it can't be used to mint *new* tokens, only the
  refresh cookie can.
- **Only an expiry timestamp in `localStorage`.** The route guard needs to know
  "is there still a session?" without a network round-trip on every navigation.
  The expiry is harmless if read or tampered with: lying about it only makes the
  guard *attempt* a request, and the **server stays the source of truth** — a
  refresh against a dead/missing cookie fails cleanly and logs the user out.

The cost of keeping the access token in memory: a hard reload loses it. That's
fine — the HttpOnly refresh cookie survives the reload, and the `authInterceptor`
silently mints a fresh access token on the first RPC (see below). The user never
notices.

### Logging in (`(public)/login/page.tsx`)

1. User submits username/password. The form calls
   `useMutation(AuthQuery.directLogin)` — a normal backend RPC.
2. On success the response carries the access token + both expiries, **and a
   `Set-Cookie` header** with the HttpOnly refresh token (the browser stores that
   automatically; JS never sees it). The handler stores the rest:
   - `setToken(res.token)` → access token, **in memory**.
   - `setTokenExpires(res.expired)` → when the access token expires (ms since epoch).
   - `setSessionExpires(res.refreshTokenExpired)` → mirrors the refresh cookie's
     expiry into `localStorage` so the guard can tell a session is alive across
     reloads. **Note:** this is the *expiry only*, not the token.
   - `setUserInfo(...)` → caches the current user in `CommonProvider` so the header
     can show their name.
3. Redirect to the original `callbackUrl` (validated with `isInternalPath` to be a
   same-origin path) or `/dashboard`. **Why validate:** an unchecked `callbackUrl`
   is an open-redirect — an attacker could send a victim to
   `/login?callbackUrl=https://evil.example` and bounce them off our trusted domain
   after login. We only accept paths starting with a single `/`.

### Attaching the token to every request (`src/lib/interceptors.ts`)

An **interceptor** wraps every RPC — it's the connect-query equivalent of a gRPC
client interceptor / HTTP middleware. `authInterceptor`:

1. If there's a live session (`hasValidSession()`) but the access token is
   **missing** (e.g. right after a reload — it's memory-only) or about to expire
   (`isTokenExpiringSoon()`, within 30s), it **silently mints/rotates** one first
   via `refreshAccessToken()` (`refresh-token.ts`). That call hits
   `AuthService.generateToken({})` with an empty body — the refresh token rides
   along in the HttpOnly cookie, and the rotated cookie comes back as `Set-Cookie`.
   - If refresh returns `null` (a genuine `Unauthenticated` — dead/revoked cookie)
     → force logout.
   - If it throws (transient network/5xx) → the error rethrows and the session is
     **left intact** so the next attempt can recover. A flaky network must never
     log the user out.
2. Reads the current in-memory token and sets `Authorization: Bearer <token>`.
3. After the call, if the backend returns `Unauthenticated`, it forces a logout
   and redirects to `/login?reason=session-expired`.

**Refresh is single-use, so it's serialized.** The server rotates the refresh
token on every use, so two concurrent refreshes with the same cookie would make
the second fail and log everyone out. `refresh-token.ts` guards this on two
levels: a module-level promise dedups parallel refreshes **in one tab**, and a Web
Lock (`navigator.locks`) serializes them **across tabs** so they take turns and
each picks up the freshly-rotated cookie.

The transport (`src/lib/transport.ts`) wires two interceptors as an onion:
`[loggingInterceptor, authInterceptor]` — the last one is closest to the network,
so auth sets the header and logging times the whole call. The transport's `fetch`
uses `credentials: "include"` so the HttpOnly refresh cookie is sent and received
cross-origin.

### Checking the session (`isAuthenticated`)

`isAuthenticated()` (in `auth.ts`) returns true when the in-memory access token is
present and unexpired, **or** `hasValidSession()` still holds (the mirrored refresh
expiry is in the future). The second clause matters: after a reload the access
token is gone, but a valid refresh cookie means the session is still alive — the
interceptor will mint a fresh access token on the next RPC. Checking only the
access token would bounce the user to `/login` on every reload despite a valid
multi-day session.

The `(private)` guard calls this; the `authInterceptor` independently
refreshes/forces-logout as needed. Two layers, same goal: never show a logged-in
UI without a usable session. Remember (Step 3) this is a **UX gate, not a security
boundary** — the Go backend authorizes every RPC regardless.

### Logging out

`useAuth().logout()` clears the in-memory access token and the `localStorage`
mirror, and broadcasts the logout to other tabs. The server-side logout RPC clears
the HttpOnly refresh cookie (JS can't, by design) — **why it matters:** clearing
only local state would leave a still-valid refresh cookie in the browser, so the
session isn't truly dead until the server expires the cookie.

### Token exchange (`token/page.tsx`)

For SSO-style logins the user lands on `/token?code=...`; that page exchanges the
code for the same access-token-in-memory + refresh-cookie pair (same
store-then-redirect pattern as direct login).

## Summary diagram

```
URL → middleware (locale) → [locale]/layout (providers) →
  (private)/layout (auth guard: session alive? else /login) →
    AppLayout (sidebar+header) →
      page.tsx → use<Feature>() → useQuery → backend RPC
                                   (authInterceptor: mint access token from the
                                    HttpOnly refresh cookie if needed, add Bearer)
```

Next: the data layer — how those RPCs actually work.
