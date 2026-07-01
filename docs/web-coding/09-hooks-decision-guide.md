# 09 — Which hook, when (and the AntD Form race condition)

Chapter 01 introduced the hooks table. This chapter is the practical follow-up:
a decision guide for **which hook to reach for**, plus a full case study of a
real bug this codebase hit — `useFormModal` prefilling a form with stale/empty
values — because the wrong tool (`useEffect`) was used for the job. That bug is
also logged in `apps/iam-web/KNOWING_ISSUE.md`; this chapter explains the
*mechanism* behind it in more depth.

## 1. The decision table

| You need to... | Use | Why |
|---|---|---|
| Store a value that should show up on screen and survive re-renders | `useState` | Calling its setter tells React "re-render with this new value." |
| Store a value you need later but that should **never** cause a re-render (a mutable "scratch" box) | `useRef` | Writing `.current` is silent — React doesn't know or care. |
| Do something **after** render, to sync with the outside world (fetch, subscribe, read `localStorage`, set `document.title`) | `useEffect` | Runs after the DOM commits; re-runs when its dependencies change. |
| Do something in reaction to a **specific user action** you already have a handler for (a click, a form submit) | Just write it in the handler | You already know exactly when it should run — no need to detect it indirectly via a state change. |
| Avoid recomputing an expensive **value** every render | `useMemo` | Memoizes the *result*, recomputes only when deps change. |
| Avoid creating a new **function identity** every render (for a memoized child, or because it's a dependency elsewhere) | `useCallback` | Memoizes the *function reference* itself. |
| React to a callback that a **library already gives you** at the exact right moment (e.g. AntD `Modal`'s `afterOpenChange`) | Use that callback directly, don't reimplement it with `useEffect` | The library knows its own internal timing; you're guessing at it. |

The single most common React mistake in this codebase (and most codebases) is
reaching for `useEffect` to react to "some state changed" when what actually
happened is a **specific, known event** (a click, an API response, a
library callback). If you can name the event, put the code there. Save
`useEffect` for genuinely passive synchronization with something outside
React's render cycle.

## 2. `useState` vs `useRef` — the render trigger

Both hold a mutable value across renders. The only question that matters:

> **Does the screen need to visually update when this value changes?**

- Yes → `useState`. Example: `open` in a modal — the UI must show/hide.
- No → `useRef`. Example: `editingRef` in `useFormModal` — it exists purely so
  a *stable* callback (`afterOpenChange`) can read the *latest* `editing`
  value without needing `editing` in its dependency array (which would force
  a new callback identity every time editing changed):

  ```ts
  // libs/ts/hooks/src/useFormModal.ts
  const editingRef = useRef(editing);
  editingRef.current = editing; // kept in sync on every render, no re-render triggered by this line itself

  const afterOpenChange = useCallback((isOpen: boolean) => {
    const current = editingRef.current; // always fresh, even though afterOpenChange itself is memoized
    // ...
  }, [form]); // doesn't need `editing` here — ref side-steps that
  ```

  If this had been written as `useCallback((isOpen) => {...}, [form, editing])`
  instead, it would work too, but the callback's identity would change on
  every `openEdit`/`close` — fine here, but the ref pattern is the standard
  way to keep a callback stable while still reading current state.

## 3. `useEffect` — what it's *for*, and the trap

**Correct use:** synchronizing a component with something React doesn't
manage — the network, the DOM, browser storage, a subscription.

```ts
useEffect(() => {
  const sub = eventBus.subscribe(id, handler);
  return () => sub.unsubscribe(); // cleanup before the next run / on unmount
}, [id]);
```

**The trap:** using `useEffect` + a dependency array to *infer* that a user
action happened, instead of just running the code in the action's own
handler. The inference is unreliable because `useEffect` runs on React's
render schedule, which is **not** synchronized with things outside React —
like a UI library's own mount/animation timing.

### Case study: `useFormModal`'s blank-form bug

This actually happened in this repo (`apps/iam-web/KNOWING_ISSUE.md`). The
original code:

```ts
// BEFORE — buggy
useEffect(() => {
  if (!open) return;
  if (editing) form.setFieldsValue(getInitialValues(editing));
  else form.resetFields();
}, [open, editing, form]);
```

The intent: "whenever the modal opens for editing, fill the form." Looks
reasonable. Here's why it silently failed for *every* field, not just one:

1. AntD's `Form` is not just React state — it's an **imperative store**.
   Each `<Form.Item>` "registers" itself into that store when it mounts.
   `form.setFieldsValue({...})` is a command that writes **only into fields
   already registered at that instant**. Write to a path with no registered
   field yet → the write is silently dropped. No error, no warning.
2. The `Modal` here uses `destroyOnHidden`, so its `<Form>` (and every
   `Form.Item` inside it) is **fully unmounted while closed** and freshly
   remounted on each open — it doesn't exist in the DOM at all between opens.
3. `openEdit(record)` does `setEditing(record); setOpen(true);` — React
   batches both into one re-render.
4. That re-render makes `open` become `true`. The `<Modal open={true}>`
   **starts its open animation** — but the animation and the actual mounting
   of `<Form>` take a bit more time; they are not instantaneous side effects
   of `open` flipping.
5. The `useEffect` above is keyed on `[open, editing, form]`, so it also runs
   right after this same render — **before** the Modal's transition has
   finished mounting the `<Form>`.
6. `form.setFieldsValue(...)` runs against a form with **zero registered
   fields** → every write is dropped.
7. A moment later the Modal finishes its transition and the `Form.Item`s
   finally mount — but nothing re-applies the values, because `initialValues`
   is only applied "the first time a field registers," and that already
   happened (with no data) before `setFieldsValue` had anything to give it.

The result: every field blank on edit, `create` unaffected (because
`resetFields()` on empty fields has no visible difference from already-empty
fields).

### The fix: don't guess the timing, use the library's own signal

AntD's `Modal` exposes `afterOpenChange(open: boolean)` — called by AntD
itself **only after** the open/close transition (and therefore the mount) is
actually finished:

```ts
// AFTER — libs/ts/hooks/src/useFormModal.ts
const afterOpenChange = useCallback((isOpen: boolean) => {
  if (!isOpen) return;
  const current = editingRef.current;
  if (current && getInitialValuesRef.current) {
    form.setFieldsValue(getInitialValuesRef.current(current));
  } else {
    form.resetFields();
  }
}, [form]);
```

```tsx
<Modal afterOpenChange={afterOpenChange} destroyOnHidden ...>
```

No `useEffect` at all. `afterOpenChange` here is **not** a React hook — it's
a plain callback function, named to match the AntD `Modal` prop it plugs
into (naming it the same makes the call site self-documenting:
`<Modal afterOpenChange={afterOpenChange}>`). AntD guarantees the `Form` is
mounted before calling it, so the race is structurally impossible — there's
no timing to get right, because you're no longer guessing at it.

### The general lesson

> If a library gives you a callback that fires at the exact moment you need
> ("after mount," "after this transition," "after this request resolves"),
> **use that callback**. Don't reconstruct the same signal by watching state
> in a `useEffect` — React's render timing and the library's internal timing
> are two different clocks, and they are not guaranteed to agree.

This generalizes beyond AntD: the same idea applies to `<img onLoad>`,
`ResizeObserver` callbacks, a video's `onEnded`, a WebSocket's `onmessage` —
whenever the *event itself* is available, prefer it over inferring the event
from a state change.

## 4. `useCallback` / `useMemo` — don't over-apply

Every `const f = () => {...}` written inside a component body is a **new
function object** on every render, even if the logic is identical. This is
usually harmless. Wrap it in `useCallback` only when that identity actually
matters:

- It's passed to a memoized child (`React.memo`) — an unmemoized function
  prop defeats the memoization, causing the child to re-render every time.
- It's returned from a **custom hook** for consumers to use as a
  dependency elsewhere, or to pass into a library prop expecting a stable
  reference (like `Modal afterOpenChange` above — AntD doesn't strictly
  require a stable reference here, but the surrounding hook's *other*
  returned callbacks, like `openEdit`/`close`, are memoized on principle
  since consumers may put them in their own `useEffect` deps).
- It's a dependency of another `useEffect`/`useMemo`, and you don't want that
  effect re-running every render just because the function got a new
  identity.

`useMemo` is the same idea for **values** instead of functions — cache an
expensive computation (filtering/sorting a large list, building a derived
object) and only recompute when its inputs change. See
`useMemo(() => listQuery.data?.organizations ?? [], [listQuery.data])` in
`04-data-fetching.md` — the memoization there isn't about "expensive
computation," it's about keeping the array **referentially stable** so it
can be a safe input to `useFreshOverrides`, which itself likely depends on
it via `useEffect`/`useMemo` internally.

If a function/value isn't passed anywhere and isn't a dependency of
anything, skip `useCallback`/`useMemo` — the bookkeeping (comparing the
dependency array every render) is pure overhead with no downstream benefit.

## 5. Quick recap

- **Will the screen change?** → `useState`. **Won't it?** → `useRef`.
- **Reacting to a known event you can name?** → put the code in that
  event's handler (a click handler, a mutation's `onSuccess`, a library's
  own callback prop). **Syncing with something outside React on an ongoing
  basis?** → `useEffect`.
- **Is a function/value's identity actually consumed by something that
  cares (memoized child, effect dependency, hook return value)?** →
  `useCallback`/`useMemo`. If not, don't bother.
- When in doubt, search for a more specific hook point before reaching for
  `useEffect` + state as a generic "detect when X happened" mechanism — it's
  the most common source of the "worked in dev, flaky in prod" class of bug.

Related: [`apps/iam-web/KNOWING_ISSUE.md`](../../apps/iam-web/KNOWING_ISSUE.md)
for this and the sibling `Form.List` mount-timing bug, and
[01 — Mental model](01-mental-model.md) for the hooks table this chapter
expands on.
