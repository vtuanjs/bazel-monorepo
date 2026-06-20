# 07 — Maintenance recipes

Concrete, step-by-step procedures for the changes you'll actually make. Each
assumes you've read chapters 04–06. Commands run from the **repo root**.

## Build, run, and test (do this via Bazel/Just — never `next build`)

```bash
just dev iam-web                 # hot-reload dev server on http://localhost:3008
bazel build //apps/iam-web/...   # production-style build
bazel test  //apps/iam-web/...   # run the vitest unit/component tests
just check                       # gazelle + build + test everything (run before pushing)

# inside apps/iam-web, for fast local feedback:
cd apps/iam-web && pnpm typecheck   # tsc --noEmit — catches type errors fast
cd apps/iam-web && pnpm lint        # next lint
```

The dev server hot-reloads: save a file and the browser updates without a manual
refresh. Log in locally with the seeded admin (`internal.admin@vtuan.js` /
`123456`) at `http://localhost:3000/en/login` — but note the dev port is 3008 when
using `just dev`; check `.claude/rules/local-dev.md` for the current mapping.

**Golden rule:** never hand-edit a `BUILD.bazel`. If you add a new file or a new
import, run `bazel run //:gazelle` to regenerate build rules.

## Recipe: add a column to a table

Say you want to show a "Last login" column on the users table.

1. Open the feature's column builder: `(private)/users/_ui/columns.tsx`.
2. Add a column object to the returned array:
   ```tsx
   {
     title: t("Users.LastLogin"),
     dataIndex: "lastLoginAt",       // must match the proto field name (camelCase)
     key: "lastLoginAt",
     render: (ts: Timestamp | undefined) => formatTimestamp(ts),
   },
   ```
3. If `lastLoginAt` isn't on `UserMessage` yet, it must be added to the **proto**
   first (see "add a backend field" below) — TypeScript won't let you read a field
   that doesn't exist on the generated type.
4. Add the `Users.LastLogin` key to `locales/en.json` and `locales/vi.json`.

No hook change needed — columns are pure presentation.

## Recipe: add a field to a create/edit form

Add a "Department" field to the register-user modal.

1. Open `(private)/users/_ui/RegisterUserModal.tsx`.
2. Add the field to the form values interface and a `<Form.Item>`:
   ```tsx
   interface RegisterUserFormValues { /* ...existing... */ department?: string; }
   // inside <Form>:
   <Form.Item name="department" label={t("Users.Department")}>
     <Input placeholder={t("Users.Department")} />
   </Form.Item>
   ```
3. Include it in the mutation input:
   ```tsx
   register.mutate({ /* ...existing... */ department: values.department ?? "" });
   ```
4. The field must exist on the `RegisterUserRequest` proto (add it backend-side
   first if not).
5. Add the translation keys.

## Recipe: add a new backend call (query or mutation)

The backend RPC must exist in the proto and be regenerated. Then on the frontend:

1. Make sure the proto change is generated: `just proto`. This regenerates both
   Go (`libs/gobuf/`) and TS (`libs/ts/api-client/src/gen/`) stubs. The new method
   appears on the relevant `XxxQuery` namespace.
2. **Read** call → in the feature hook:
   ```ts
   const detailQuery = useQuery(UserQuery.getUser, { id });
   ```
3. **Write** call → in the feature hook, following the standard mutation shape:
   ```ts
   const updateMutation = useMutation(UserQuery.updateUser, {
     onSuccess: async (res) => {
       message.success(t("Users.UpdateSuccess"));
       if (res.user) rememberUser(res.user);   // mask replica lag
       await invalidateList();
     },
     onError: (err) => handleError(err),
   });
   ```
4. Expose a handler in the hook's returned object and wire it to a button/form in
   the page or a `_ui` component.

## Recipe: add a whole new feature page

Add a `sessions` admin screen (`/sessions`).

1. Create the folder and the standard files under `(private)/`:
   ```
   (private)/sessions/
     page.tsx
     _logic/useSessions.tsx
     _ui/columns.tsx
   ```
   Copy `users/` as a template and adapt — it's the canonical example.
2. In `_logic/useSessions.tsx`: `useQuery(SessionQuery.listSessions, input)`,
   `useFreshOverrides`, mutations + `invalidateList`, build columns, return a flat
   object. (Chapter 05.)
3. In `page.tsx`: call the hook, `usePageMeta("sessions", [{ title: t("Nav.Sessions") }])`,
   render `<PageCard><FilterForm/><TableWithError/></PageCard>`.
4. Add the sidebar entry in `src/components/AppLayout/` (the Sidebar menu) so users
   can navigate to it, and the `Nav.Sessions` translation key.
5. Add `data-testid="sessions-page"` etc. for browser tests.
6. Run `bazel run //:gazelle` (new files), then `bazel build //apps/iam-web/...`.

The route URL comes for free from the folder name — no router config to edit.

## Recipe: add a detail page

For a row-click-through detail (like organizations):

1. Create `(private)/<feature>/[id]/page.tsx`.
2. Unwrap the param with React 19's `use`:
   ```tsx
   export default function DetailPage({ params }: { params: Promise<{ id: string }> }) {
     const { id } = use(params);
     // ...render Tabs, each tab a _ui/*Tab with its own _logic hook
   }
   ```
3. Link to it from the list's actions column with `@/navigation`'s `Link` (so the
   locale is preserved): `<Link href={`/organizations/${record.id}`}>View</Link>`.

## Recipe: add or change UI text

1. Add the key to `locales/en.json` (source of truth) **and** `locales/vi.json`.
   Keep the same nested structure (`"Users": { "LastLogin": "Last login" }`).
2. Use it: `const t = useTranslations(); t("Users.LastLogin")`.
3. Because missing keys are permissive, the app won't crash if you forget vi — but
   Vietnamese users would see the raw key, so always fill both.

## Recipe: debug a failing backend call

1. **Open the browser devtools console** (F12). In dev, `loggingInterceptor` prints
   every RPC: `[connect] iam.v1.UserService/ListUsers ✓ 42ms` (or `✗` with the
   error). This tells you which call failed and how long it took.
2. **Network tab** → filter to the request → inspect the response. Connect errors
   carry a gRPC code and message.
3. **Check the code:** is it `Unauthenticated`? Then it's a token/auth issue —
   `useConnectError` will have redirected you to login. Is it `InvalidArgument`?
   The request shape is wrong — compare your input object's field names to the
   proto (camelCase).
4. **In code**, errors surface through the `error` field of `useQuery` (render via
   `TableWithError`) or the `onError` of `useMutation` (`useConnectError` toasts
   it). Make sure new mutations actually pass `onError: handleError`.
5. Confirm the backend is reachable: `.env` → `NEXT_PUBLIC_API_URL` should point at
   the running `iam-service` (`http://localhost:4000` locally).

## Recipe: write/run a test

- **Unit/component tests** use **vitest** + Testing Library, with a **mock
  transport** so no real backend is needed. Helpers are in `src/test/connect.tsx`
  (`createMockTransport()`, `renderWithProviders()`). Put a `*.test.ts(x)` next to
  the code it covers (see `src/hooks/useFreshOverrides.test.ts`,
  `src/lib/auth.test.ts` for patterns).
- Run them: `bazel test //apps/iam-web/...` or `cd apps/iam-web && pnpm test`.
- **Browser (e2e) tests** are Playwright specs in `apps/iam-web/browser-tests/`,
  run **outside** Bazel via `just` recipes. Prefer the `browser-test` skill. They
  rely on the `data-testid` anchors from chapter 06.

## Recipe: after changing imports or adding files

```bash
bazel run //:gazelle           # regenerate BUILD.bazel for new files/imports
bazel build //apps/iam-web/...  # confirm it builds
```

If you added a brand-new npm dependency (rare), it must go in `package.json` and
the workspace must be re-synced — coordinate with someone who knows the Bazel
JS rules, and **never** hand-edit `BUILD.bazel`.

## Quick "where do I change…" table

| Change | File(s) |
|---|---|
| Table columns | `<feature>/_ui/columns.tsx` |
| A form | `<feature>/_ui/*Modal.tsx` / `*Drawer.tsx` |
| Fetch/mutate logic | `<feature>/_logic/use<Feature>.ts(x)` |
| Page composition | `<feature>/page.tsx` |
| Sidebar / header | `src/components/AppLayout/` |
| Theme / colors | `src/theme/themeConfig.ts` + `src/styles/tokens.scss` |
| Auth / tokens | `src/lib/auth.ts`, `src/lib/interceptors.ts` |
| Error handling | `src/lib/connect-error.ts` |
| Text / translations | `locales/en.json`, `locales/vi.json` |
| Backend contract | the proto, then `just proto` |
