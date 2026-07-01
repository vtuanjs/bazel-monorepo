# Known Issues

A running log of non-obvious traps in `iam-web` and how to fix them fast. Add a
new `##` section per issue.

---

## AntD `Form.List` loses its values when conditionally mounted

**Symptom**

A dynamic field array built with AntD `<Form.List>` shows up **empty on edit**,
even though the data is clearly there. Plain top-level fields in the same form
populate fine — only the `Form.List` (or any field behind a conditional render)
comes up blank.

First seen in `_ui/FieldFormModal.tsx`: editing a `SELECT` field rendered no
option rows.

**Why it happens**

AntD `Form` is an **imperative store of currently-mounted fields**. Two rules
combine to cause the bug:

1. `form.setFieldsValue(...)` writes **only to fields mounted at that instant**.
   It is a command, not a stored intention — a write to an unmounted field path
   is silently dropped.
2. `initialValues` are applied **once, when a field first registers** — they are
   *not* re-applied when a field mounts later.

The trap appears when the field is **conditionally mounted on React state**,
because React state updates are asynchronous/batched. On open:

```
afterOpenChange fires
  ├─ setFieldType("SELECT")        // queued — NOT applied this tick
  └─ setFieldsValue({ options })   // runs NOW, but Form.List isn't mounted yet
                                    // → write hits nothing, lost
─ React re-renders ─
  └─ fieldType is now "SELECT" → Form.List finally mounts (value already gone)
```

Top-level fields (`key`, `name`, …) work because they are **always mounted** and
win the race. Only the field behind the `fieldType === "SELECT"` gate loses it.
Using `Form.useWatch` instead of local state does **not** fix it — the watch is
also async, so the gate still resolves a tick late.

**Fixes (pick one)**

- **Manage the array in React state (recommended for simple optional sub-lists).**
  `useState` does not care whether a component is mounted, so the mount-timing
  race disappears. Render rows from that state and validate manually on submit.
  This is what `FieldFormModal.tsx` does — see the file comment on the component.
  Trade-off: you give up `Form.List`'s built-in per-row validation and stable
  row keys, so re-implement those by hand if you need them.

- **Mount `Form.List` unconditionally; hide it with CSS** (`display:none` /
  a `hidden` wrapper) when it shouldn't show, and gate its validator on the
  type. Now it's always in the store, so `setFieldsValue`/`initialValues`
  populate normally. Trade-off: an always-present hidden field. Prefer this when
  the array is rich (per-row validation, many rows) and worth keeping in the form.

**What does NOT work**

- `form.setFieldsValue({ options })` in `afterOpenChange` while the list is
  conditionally rendered — loses the race described above.
- Keying the `<Form>` to force a remount with `initialValues` — still races with
  the state-gated conditional.

**How to recognise it next time**

> A `Form.List` (or any `Form.Item`) behind a `{someState && <…/>}` conditional
> comes up empty on edit, while always-rendered fields populate fine.

→ It's the mount-timing race. Apply one of the two fixes above.

---

## Edit modals via `useFormModal` came up completely blank — every field, not just conditional ones

**Symptom**

Every field in an edit modal built on the shared `useFormModal` hook
(`@vtuanjsorg/hooks`) showed empty/placeholder on open — not just a
conditionally-rendered field, but plain always-mounted `Input`/`Select` fields
too (e.g. `OrgRolesTab.tsx`'s Name/Description, `OrgMembersTab.tsx`'s
Role/Job title).

**Why it happened**

`useFormModal` used to prefill via a plain `useEffect` keyed on `[open, editing, form]`:

```ts
useEffect(() => {
  if (!open) return;
  if (editing) form.setFieldsValue(getInitialValues(editing));
  else form.resetFields();
}, [open, editing, form]);
```

`openEdit` sets `editing` and `open` in the same batch, so this effect fires in
the same tick the Modal starts its open transition — before AntD's
`destroyOnHidden` Modal has actually mounted the `<Form>` into the DOM. The
write lands on nothing and is silently dropped, same failure mode as the
`Form.List` case above, but affecting the *entire* form instead of one field.
It was easy to miss because `openCreate` (the `else` branch, `resetFields()`)
has no visible effect either way, so only edit flows ever exposed it.

**Fix**

`useFormModal` now exposes an `afterOpenChange(open: boolean)` callback instead
of doing the prefill in a `useEffect`. Wire it into the Modal:

```tsx
const { form, afterOpenChange, ... } = useFormModal(...);
<Modal afterOpenChange={afterOpenChange} destroyOnHidden ... >
```

AntD calls `afterOpenChange(true)` only once the open transition (and thus the
Form mount) is actually finished, so `setFieldsValue` always lands on a live
field. `EntityFormModal` (`@vtuanjsorg/components`) forwards an optional
`afterOpenChange` prop the same way — pass `modal.afterOpenChange` (or
`crud.modal.afterOpenChange` for `useEntityCrud` pages) whenever you use it.

**How to recognise it next time**

> An edit modal shows completely empty fields (not just one conditional field)
> immediately on open, and the create flow looks fine.

→ Check whether the Modal's `afterOpenChange` is wired to the hook's
`afterOpenChange`. If a consumer skips it, prefill silently no-ops.

For the underlying "why `useEffect` was the wrong tool here" mechanism, see
[`docs/web-coding/09-hooks-decision-guide.md`](../../docs/web-coding/09-hooks-decision-guide.md).
