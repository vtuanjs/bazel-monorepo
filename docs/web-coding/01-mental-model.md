# 01 — The mental model

Before any iam-web specifics, you need a working model of what a browser app *is*.
This chapter builds it from backend analogies. If you already know React, skim to
the next chapter.

## 1. What runs where

In a Go service, your code runs on the server. In a frontend app there are **two
runtimes**, and confusing them is the #1 source of bugs:

| | Runs where | Analogy |
|---|---|---|
| **Server-side render (SSR)** | Node.js process, once per request | Like your Go handler producing an initial HTML response |
| **Client-side (browser)** | The user's browser, continuously | A long-lived process that reacts to clicks, with its own memory |

Next.js (our framework) does **both**: it renders an initial HTML page on the
server for speed/SEO, then "hydrates" it in the browser so it becomes
interactive. After that, the app lives in the browser and talks to the backend
over the network — it does **not** round-trip to the Next.js server for each
click.

**Why this matters to you:** the browser has things the server doesn't
(`window`, `localStorage`, `document`) and vice versa. Code that touches
`localStorage` must guard with `typeof window !== "undefined"` or it crashes
during SSR. You'll see this guard everywhere in `src/lib/auth.ts` — that's why.

A file marked `"use client"` at the top says "this code is meant to run in the
browser." Almost every file in this app has it, because an admin portal is highly
interactive. Think of `"use client"` as "this is browser code, it may use state,
events, and browser APIs."

## 2. HTML, CSS, JavaScript — the three layers

- **HTML** = the structure (a tree of elements: headings, tables, buttons). Like a
  nested struct describing what's on screen.
- **CSS** = the styling (colors, spacing, layout). We rarely write raw CSS here;
  Ant Design and design tokens handle it (chapter 06).
- **JavaScript/TypeScript** = the behavior (what happens on click, what data to
  fetch).

**TypeScript** is JavaScript plus a type system. For you it will feel familiar:
`interface`, generics, structural typing. The big differences from Go:
- Types are erased at runtime (they're compile-time only, like Go generics but
  more so — there's no reflection on them).
- `null` and `undefined` are distinct values you handle explicitly (`?.`, `??`).
- Everything is single-threaded and asynchronous via `Promise` (≈ a future).
  `await` is like blocking on a channel, but it never blocks the one thread.

## 3. React: the core idea

React is the library that turns **data → UI**. The mental model is a single pure
function:

```
UI = f(state)
```

You don't write "find the table row and update cell 3" (that's the old, manual
DOM way). Instead you describe what the UI *should look like* for the current
data, and when the data changes React re-runs your function and efficiently
updates only what changed. This is **declarative** — closer to a SQL `SELECT`
(describe the result you want) than to imperative DOM mutation.

A **component** is one of those functions. It takes inputs called **props** and
returns a description of UI (written in JSX — see below):

```tsx
function Greeting({ name }: { name: string }) {
  return <h1>Hello, {name}</h1>;
}
```

- `Greeting` is a component (a function).
- `{ name }` are its **props** — like function parameters / a request struct.
  Props flow **down** from parent to child and are read-only to the child.
- The `<h1>…</h1>` is **JSX**: HTML-like syntax that compiles to function calls.
  `{name}` drops a JS value into the markup. JSX is just sugar — `<h1>x</h1>`
  becomes `React.createElement("h1", null, "x")`.

You compose components like you compose functions:
`<Page><Table/><Modal/></Page>`. A page is a tree of components.

## 4. State and re-rendering

**State** is a component's mutable memory that survives re-renders and, when
changed, *triggers* a re-render. You create it with the `useState` hook:

```tsx
const [open, setOpen] = useState(false); // open starts false
// ...
<Button onClick={() => setOpen(true)}>Open</Button>
```

- `open` is the current value.
- `setOpen` is the only way to change it. Calling it tells React "this value
  changed, re-run this component." You **never** assign `open = true` directly —
  React wouldn't know to re-render.
- After `setOpen(true)`, the component function runs again, now with
  `open === true`, and the UI reflects the new value.

Mental model: the component function runs **over and over**, every time its state
or props change. So treat the function body as "describe the UI for *right now*."
Don't put side effects (network calls, timers, localStorage writes) directly in
the body — they'd fire on every render.

## 5. Hooks

A **hook** is a function whose name starts with `use…`. Hooks are how a component
"plugs into" React features (state, lifecycle, context) and how we package
reusable logic. Built-in ones you'll see constantly:

| Hook | What it does | Backend analogy |
|---|---|---|
| `useState` | local mutable value that triggers re-render | a field on a request-scoped struct |
| `useEffect` | run a side effect *after* render (and clean it up) | a deferred/init step tied to lifecycle |
| `useMemo` | cache an expensive computed value between renders | memoization |
| `useCallback` | cache a function identity between renders | (avoids needless re-runs downstream) |
| `useRef` | a mutable box that does **not** trigger re-render | a pointer you stash without notifying anyone |
| `useContext` | read shared data from an ancestor without prop-drilling | reading from a request `context.Context` |

**Custom hooks** are functions you write that call other hooks. This is the key
pattern in this app: a feature's entire logic lives in a custom hook like
`useUsers()`. A custom hook is "a reusable bundle of stateful logic" — the
frontend equivalent of extracting a service/usecase struct.

### Two rules for hooks (the compiler enforces them)

1. **Only call hooks at the top level** of a component or another hook — never
   inside an `if`, loop, or nested function. React tracks hooks by call order, so
   the order must be identical on every render.
2. **Only call hooks from components or other hooks**, not plain functions.

If you respect those two rules, hooks behave predictably.

### `useEffect` deserves a closer look

`useEffect` runs code *after* the render commits, and re-runs it when its
**dependency array** changes:

```tsx
useEffect(() => {
  // runs after render, and again whenever `id` changes
  doSomething(id);
  return () => cleanup(); // optional: runs before the next effect / on unmount
}, [id]); // dependency array
```

- Empty array `[]` → run once on mount (≈ a constructor / startup hook).
- `[id]` → run on mount and whenever `id` changes.
- This is how the auth guard checks the session "on every pathname change"
  (chapter 03) and how the app reads `localStorage` only in the browser, after
  the server render.

## 6. Putting it together — the loop

1. Component runs, returns JSX describing the UI.
2. React renders it to the screen.
3. User interacts (clicks a button) → an event handler calls a `setState`.
4. React re-runs the affected component with the new state.
5. The returned JSX differs → React updates just the changed DOM.
6. Back to step 2.

Data fetching slots into this loop: a hook kicks off a network request, and while
it's in flight the component renders a loading state; when the data arrives the
hook's state updates and the component re-renders with the data. Chapter 04 shows
exactly how, because we never do that by hand — `connect-query` does it for us.

## 7. The npm / package world

- **`package.json`** ≈ `go.mod`: declares dependencies and scripts.
- **`node_modules/`** ≈ the module cache, but vendored locally per package.
- **pnpm** is the package manager (like `go mod`), and this is a **monorepo
  workspace**: `@vtuanjsorg/ui` and `@vtuanjsorg/api-client` are local packages
  (`workspace:*`), not downloaded from the internet. `@vtuanjsorg/ui` lives in
  `libs/ts/`; `@vtuanjsorg/api-client` (generated proto stubs) lives in `libs/tsbuf/`.
- We **never** run `next build`/`pnpm build` directly — everything goes through
  **Bazel** and **Just**, exactly like the Go services. See chapter 07.

You now have enough model to read real code. Next: the project structure.
