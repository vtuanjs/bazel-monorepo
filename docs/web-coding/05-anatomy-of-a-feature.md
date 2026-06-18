# 05 — Anatomy of a feature

Every screen in this app follows the **same shape**. Learn it once on the `users`
feature and you can read all the others (`organizations`, `roles`,
`feature-flags`, `configs`) by analogy. This is the single most useful chapter for
day-to-day maintenance.

## The standard layout

```
(private)/users/
  page.tsx                  # thin shell: calls one hook, renders Ant Design components
  _logic/
    useUsers.tsx            # THE hook: query + mutations + filter/pagination + modal state
  _ui/
    columns.tsx             # buildUserColumns({ t, ... }) → the AntD table columns
    RegisterUserModal.tsx   # the create form (a Modal)
    UserDetailDrawer.tsx    # the detail view (a Drawer)
```

The rule (from `web-ts-style.md`):
- **`page.tsx`** is a thin `"use client"` shell — calls one hook, renders. No data
  logic inline.
- **`_logic/use<Feature>.ts(x)`** is one cohesive hook owning the list query,
  mutations (with invalidation), derived column defs, and modal/drawer state.
  Returns a flat object the page spreads. (`.tsx` when it builds JSX like columns;
  `.ts` otherwise.)
- **`_ui/`** holds presentational pieces: a `columns.tsx` builder, modals, drawers,
  tab bodies. These take props and render — they don't fetch.

Separation of concerns: the **hook decides**, the **UI displays**. Same instinct
as keeping your usecase layer free of transport details.

## Walkthrough: `useUsers.tsx` (the brain)

Open `(private)/users/_logic/useUsers.tsx` and read along. It's the reference
implementation of everything in chapter 04.

**1. Wire up the shared services** (top of the hook):

```ts
const t = useTranslations();          // translation function (chapter 06)
const { message } = App.useApp();     // AntD toast popups (NOT static message.*)
const handleError = useConnectError(); // standard onError handler
const transport = useTransport();      // needed to build invalidation keys
const queryClient = useQueryClient();  // the React Query cache handle
```

**2. Local UI state** — note this is *UI* state, not server data:

```ts
const [filterForm, setFilterForm] = useState(EMPTY_FILTER);      // what's typed in the filter bar
const [appliedFilter, setAppliedFilter] = useState(EMPTY_FILTER);// what's actually been submitted
const { page, pageSize, setPage, setPageSize, resetPage } = useListPageState(10);
const [detailUserId, setDetailUserId] = useState<string | null>(null); // which row's drawer is open
const [registerOpen, setRegisterOpen] = useState(false);          // is the create modal open
```

Why two filter states? `filterForm` updates on every keystroke (so the inputs are
responsive), but the query only re-runs when the user clicks "Search", which
copies `filterForm` into `appliedFilter`. This avoids a request per keystroke.

**3. Build the query input, then query:**

```ts
const listInput = useMemo(() => ({
  filter: buildFilter(appliedFilter),
  pagination: { skip: (page - 1) * pageSize, limit: pageSize },
}), [appliedFilter, page, pageSize]);

const listQuery = useQuery(UserQuery.listUsers, listInput);
```

`useMemo` keeps `listInput` stable between renders unless its inputs change — so
the query key only changes when the filter or page actually changes.
`buildFilter` is a small pure helper that converts the UI's tri-state selects
(`"any" | "true" | "false"`) into the proto filter (omitting `"any"` so the
backend doesn't constrain on it). Feature-only pure helpers like this live right
in `_logic/`.

**4. Wrap the list for replication-lag masking** (chapter 04):

```ts
const listedUsers = useMemo(() => listQuery.data?.users ?? [], [listQuery.data]);
const { records: users, remember: rememberUser, pendingIds } = useFreshOverrides(listedUsers);
```

**5. The invalidation helper** (partial key → refreshes all filter variants):

```ts
const invalidateList = useCallback(() =>
  queryClient.invalidateQueries({
    queryKey: createConnectQueryKey({ schema: UserQuery.listUsers, transport, cardinality: "finite" }),
  }), [queryClient, transport]);
```

**6. The mutations** — one per backend action, all the same shape:

```ts
const activateMutation = useMutation(UserQuery.activateUser, {
  onSuccess: async (res) => {
    message.success(t("Users.ActivateSuccess")); // toast
    if (res.user) rememberUser(res.user);         // mask lag
    await invalidateList();                        // refresh table
  },
  onError: (err) => handleError(err),             // standard error toast/redirect
});
// blockMutation, unlockMutation follow the identical pattern.
```

Then thin click handlers wrap them: `handleActivate = (id) => activateMutation.mutate({ id })`.

**7. Derive the table columns** — memoized, delegated to the `_ui` builder:

```ts
const columns = useMemo(() => buildUserColumns({
  t, actionPending,
  onActivate: handleActivate,
  onBlock: handleBlock,
  onUnlock: handleUnlock,
  onView: (id) => setDetailUserId(id),
}), [t, actionPending, handleActivate, handleBlock, handleUnlock]);
```

The hook passes its handlers *down* into the column builder. The buttons in each
row will call back *up* through these. This is the universal React data-flow:
**props down, events up.**

**8. Return one flat object** with everything the page needs — data, table props,
filter handlers, and modal open/close functions:

```ts
return {
  users, pendingIds, total, isLoading, isFetching, error,
  columns, page, pageSize, onTableChange,
  filterForm, setFilterForm, applyFilter, resetFilter,
  detailUserId, closeDetail, registerOpen, openRegister, closeRegister,
  invalidateList,
};
```

That flat object is the hook's public API. The page just spreads it.

## Walkthrough: `page.tsx` (the face)

`(private)/users/page.tsx` is deliberately boring — that's the point. It:

1. Calls the hook and destructures its return:
   ```ts
   const { users, columns, page, pageSize, total, applyFilter, ... } = useUsers();
   ```
2. Sets page metadata for the shell:
   ```ts
   usePageMeta("users", [{ title: t("Nav.Users") }]); // highlight sidebar + breadcrumb
   ```
3. Renders the standard composition:
   ```tsx
   <PageCard title=… action={<Button onClick={openRegister}>Register</Button>}>
     <FilterForm onFinish={applyFilter} onReset={resetFilter} onReload={invalidateList}>
       …filter inputs bound to filterForm/setFilterForm…
     </FilterForm>
     <TableWithError
       rowKey="id" error={error} columns={columns} dataSource={users}
       rowClassName={freshRowClassName(pendingIds)}
       loading={isLoading || isFetching}
       onChange={onTableChange}
       pagination={{ current: page, pageSize, total, showSizeChanger: true }}
     />
   </PageCard>
   <RegisterUserModal open={registerOpen} onClose={closeRegister} onSuccess={invalidateList} />
   <UserDetailDrawer userId={detailUserId} open={detailUserId !== null} onClose={closeDetail} />
   ```

Notice the reused building blocks: `PageCard`, `FilterForm`, `TableWithError`
(from `@/components/common`), and `Button`/`Table`/`Modal` (from Ant Design). The
page is mostly **wiring named pieces together** — almost no original UI.

## Walkthrough: `columns.tsx` (presentational)

`_ui/columns.tsx` exports `buildUserColumns({...})` returning an array of AntD
column definitions. Each column has:
- `title` — the header (`t("Common.Email")`, translated).
- `dataIndex` / `key` — which field of the row to show.
- optional `render(value, record)` — custom cell rendering. Examples from this
  file:
  - status as a colored tag: `<StatusTag tone={activated ? "success" : "default"}>…`
  - a timestamp through the formatter: `formatTimestamp(ts)`
  - an **actions** column that conditionally shows Activate/Block/Unlock buttons
    based on the row's state, each wrapped in a `ConfirmButton` (button + "are you
    sure?" popconfirm) that calls the `onActivate`/`onBlock`/… callback passed in.

This file is pure presentation — it receives `t` and the callbacks as arguments
and never fetches anything. That's why it can live in `_ui/`.

## Walkthrough: `RegisterUserModal.tsx` (a form)

`_ui/RegisterUserModal.tsx` is the create form. Forms in Ant Design use a `Form`
instance you get from `Form.useForm()`:

```tsx
const [form] = Form.useForm<RegisterUserFormValues>();

const register = useMutation(UserQuery.registerUser, {
  onSuccess: async () => { message.success(...); form.resetFields(); await onSuccess(); onClose(); },
  onError: (err) => handleError(err),
});

const handleOk = async () => {
  try {
    const values = await form.validateFields(); // runs the rules; throws if invalid
    register.mutate({ email: values.email, password: values.password, ... });
  } catch { /* invalid fields are highlighted inline by the form */ }
};
```

- Each field is a `<Form.Item name="email" rules={[{ required: true, ... }, { type: "email", ... }]}>`
  wrapping an `<Input/>`. The `rules` are declarative client-side validation —
  required, email format, min length. (The backend validates too; this is just
  fast feedback.)
- `form.validateFields()` returns the values or throws — on throw, the form shows
  inline errors and we do nothing.
- `confirmLoading={register.isPending}` disables the OK button while the RPC runs.
- On success it resets the form, asks the parent to refresh (`onSuccess` =
  `invalidateList`), and closes.

The modal is **controlled by the parent**: the page owns `registerOpen` and passes
`open` + `onClose`. The modal doesn't decide when it's visible — props down,
events (close/success) up.

## Variations you'll see in other features

Same skeleton, minor differences:

- **`organizations/`** has a **detail page**: `[orgId]/page.tsx`. Detail routes
  unwrap the URL param with React 19's `use(params)`, then render AntD `Tabs`
  where each tab (`OrgDetailTab`, `OrgMembersTab`, `OrgRolesTab` in `_ui/`) has its
  own `_logic` hook (`useOrgMembers`, `useOrgRoles`, …). So a complex screen is
  several feature-shaped units composed under one page.
- **`configs/`** also has a `[id]/page.tsx` detail route and splits its logic into
  `useConfigList` + `useConfigDetail`.
- **`feature-flags/`** builds columns in `_ui/columns.tsx` and uses an `EditFlagModal`
  and an `OrgPicker` — same modal/columns split.
- **`roles/`** and **`dashboard/`** are simple enough to be mostly self-contained
  in `page.tsx`.

When you open any feature, look for: the `page.tsx` shell, the `_logic/use*` hook
(start here for behavior), and the `_ui/*` pieces (start here for appearance).
That's the whole map.

Next: the UI toolkit those pieces are built from.
