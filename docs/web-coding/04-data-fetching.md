# 04 — Talking to the backend (connect-query)

This is the chapter that matters most to you as a backend engineer, because it's
where the frontend meets the API you already know. The good news: there is **no
hand-written HTTP code**. You call generated, typed clients and a library manages
the rest.

## The pieces

| Piece | What it is | Backend analogy |
|---|---|---|
| `@vtuanjsorg/api-client` | generated TS proto clients + message types | generated Go gRPC stubs |
| Connect-RPC transport | the configured HTTP client to the backend | a gRPC `ClientConn` |
| **React Query** | an in-memory cache of server data keyed by query | a request-scoped cache, but app-wide |
| **connect-query** | glue: `useQuery`/`useMutation` hooks per RPC method | — |

**Connect-RPC** is a protocol that speaks gRPC-compatible APIs over plain HTTP so
browsers can call them. Our `iam-service` serves it on `:4000`. You don't deal
with the wire format — the transport does.

## Queries: reading data

A **query** is a read (GET-like, cacheable). You call `useQuery` with a generated
method descriptor and a plain input object:

```ts
import { UserQuery } from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";

const listQuery = useQuery(UserQuery.listUsers, {
  filter: { role: "admin" },
  pagination: { skip: 0, limit: 10 },
});
```

- `UserQuery.listUsers` is the generated descriptor for the `ListUsers` RPC. The
  service namespaces are `AuthQuery`, `UserQuery`, `OrganizationQuery`,
  `RoleQuery`, `FeatureFlagQuery`, `OrgConfigQuery`, `HealthQuery`. Methods are
  camelCase versions of the proto RPCs.
- The second argument is the **request message** as a plain object. Fields are
  **camelCase** versions of the proto fields. TypeScript checks this against the
  generated request type — a wrong field name won't compile.

`useQuery` returns an object describing the request's current state:

```ts
const {
  data,        // the response message (undefined until it arrives)
  isLoading,   // true on the FIRST load (no data yet)
  isFetching,  // true whenever a request is in flight (incl. background refetch)
  error,       // a ConnectError if the call failed
  refetch,     // function to manually re-run
} = listQuery;
```

You render based on these. Because the hook re-runs the component when `data`
arrives (chapter 01), you simply describe "loading → table; error → alert;
data → rows" and React handles the transitions.

### How the cache works (the important mental shift)

React Query **caches** each query by a key derived from `(method, input)`. So two
components asking for the same users list with the same filter share one cached
result and one network request. The cache also enables:
- **Automatic refetch** when the data goes stale or the window refocuses.
- **Deduplication** of identical in-flight requests.
- **Invalidation** — telling the cache "this data changed, refetch it" (below).

You almost never store fetched data in `useState`. The query cache *is* your
server-state store. Local `useState` is only for **UI** state (which modal is
open, the current filter form values).

## Mutations: changing data

A **mutation** is a write (create/update/delete). You call `useMutation`:

```ts
import { useMutation } from "@connectrpc/connect-query";

const activate = useMutation(UserQuery.activateUser, {
  onSuccess: async (res) => {
    message.success("Activated");
    await invalidateList();   // refresh the table so it reflects the change
  },
  onError: (err) => handleError(err),
});

// later, in a click handler:
activate.mutate({ id });            // fire-and-forget
// or: await activate.mutateAsync({ id });   // await the result
```

It returns `{ mutate, mutateAsync, isPending, ... }`:
- `mutate(input)` triggers the call; `mutateAsync` returns a Promise.
- `isPending` is true while in flight — wire it to a button's `loading` prop to
  disable double-submits.
- `onSuccess(response)` / `onError(error)` are your callbacks.

Unlike queries, mutations are **not** cached and don't run automatically — you
call them in response to a user action.

## Invalidation: keeping lists fresh after a write

When you change data, the cached list is now stale. You tell React Query to
refetch it by **invalidating** its key. The catch: a list query's key includes
its input (filter + pagination), and you want **every** variant to refresh, not
just the current one. So you build a **partial key** (the method, no input):

```ts
import { createConnectQueryKey, useTransport } from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";

const transport = useTransport();
const queryClient = useQueryClient();

const invalidateList = () =>
  queryClient.invalidateQueries({
    queryKey: createConnectQueryKey({
      schema: UserQuery.listUsers,
      transport,
      cardinality: "finite",
    }),
  });
```

Calling `invalidateList()` after a mutation marks all `listUsers` cache entries
stale; React Query refetches the active ones, and the table updates itself.
**Pattern:** every mutation's `onSuccess` calls `invalidateList()`.

## Errors: `useConnectError`

Every failed RPC rejects with a `ConnectError` that carries a gRPC `Code` (the
same codes you return from the backend: `NotFound`, `InvalidArgument`,
`Unauthenticated`, …). `src/lib/connect-error.ts` gives you helpers and one hook
you wire into `onError`:

```ts
const handleError = useConnectError();
useMutation(UserQuery.blockUser, { onError: handleError });
```

`useConnectError()` returns a handler that:
- **Ignores** `Canceled` errors (these happen when a component unmounts mid-request
  — not real failures).
- On `Unauthenticated`, clears the session and redirects to `/login`.
- Otherwise shows the server's clean message via AntD `message.error(...)`. It
  uses `rawMessage` so the user sees your backend's error text without a `[code]`
  prefix.

For one-off needs there are pure helpers too: `connectMessage(err)`,
`connectCode(err)`, `isCode(err, Code.NotFound)`, `isUnauthenticated(err)`.

## Timeouts and cancellation

- The transport sets `DEFAULT_TIMEOUT_MS = 15_000`; Connect sends it as a deadline
  to the server. On expiry you get `Code.DeadlineExceeded`.
- connect-query passes React Query's `AbortSignal` through, so navigating away
  **cancels** in-flight requests automatically (you get `Code.Canceled`, which
  `useConnectError` ignores).
- Override per call with a `timeoutMs` call option when a specific RPC needs longer.

## Proto types in the UI

Response messages are generated TypeScript types (e.g. `UserMessage`). A few
quirks to know:
- **`bigint`** is used for 64-bit integer proto fields (JS numbers can't hold them
  safely). You'll see `bigint` for things like timestamps-in-ms.
- **`Timestamp`** (the well-known type) is `{ seconds, nanos }`, not a `Date`.
  **Never render it raw** — pass it through `formatTimestamp()` from
  `@/utils/format`.
- To **construct** a message object (rare — mostly for `setUserInfo`), use
  `create(UserMessageSchema, {...})` from `@bufbuild/protobuf`, not a bare object
  literal.

## The replication-lag trick: `useFreshOverrides`

This is the one genuinely non-obvious pattern, and it solves a backend-shaped
problem you'll recognize.

**The problem:** the backend reads lists from a **read replica** that lags behind
the primary. So right after you create/update/delete and then `invalidateList()`,
the refetch can hit the replica *before* it has caught up — and return the **old**
data, making the UI look like your change was lost.

**The fix:** `useFreshOverrides` (in `@/hooks`) keeps your just-mutated change
visible on top of the fetched list until the replica catches up, then quietly
steps aside. It works because every entity carries an `updatedAt` timestamp it can
compare against.

How you use it (see `users/_logic/useUsers.tsx` for the live example):

```ts
// 1. Memoize the raw list from the query.
const listed = useMemo(() => listQuery.data?.users ?? [], [listQuery.data]);

// 2. Wrap it. `records` is what you render; remember/forget feed it mutations.
const { records: users, remember, forget, pendingIds } = useFreshOverrides(listed);

// 3. On create/update success: remember the returned entity.
onSuccess: async (res) => { if (res.user) remember(res.user); await invalidateList(); }

// 4. On delete success: tombstone the id.
onSuccess: async () => { forget(id); await invalidateList(); }
```

What it does internally:
- `remember(entity)` — inserts the row if it's new, or overrides the stale row by
  `id` if the fetched copy is older (`updatedAt` comparison). Drops the override
  automatically once the refetched list is at least as fresh.
- `forget(id)` — hides a deleted row until the replica stops returning it.
- `pendingIds` — ids of just-changed rows, used purely to **highlight** them
  briefly (3s). Pair with `freshRowClassName(pendingIds)` on the table's
  `rowClassName` for the fade-in effect.

**Caveat** (documented in the source): with server-side pagination, an inserted
create or hidden delete only reconciles on the page that actually contains/drops
the row, and the server's `total` count isn't adjusted. Good enough for the lag
window; not a general client-side cache.

You don't need to understand its internals to use it — just follow the
remember/forget wiring. But now you know *why* it exists.

## Putting a feature's data layer together

That's every concept you need. In practice they all live in one
`use<Feature>` hook: a `useQuery` for the list, `useFreshOverrides` over it,
several `useMutation`s each calling `invalidateList()` and `remember`/`forget`
in `onSuccess` and `handleError` in `onError`. Chapter 05 reads exactly that.
