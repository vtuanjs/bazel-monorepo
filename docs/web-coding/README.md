# Web Coding Guide — `iam-web` for backend engineers

This guide teaches you how the **`apps/iam-web`** frontend works, written for someone
who is strong on the backend (Go, gRPC, SQL) but new to the browser, React, and
TypeScript UI code. The goal is that after reading it you can **read, debug, and
maintain** this app on your own.

It does **not** assume you know HTML/CSS/React. Where a frontend concept has a
backend equivalent, we point it out so you can map new ideas onto things you
already know.

## How this app fits the system

`iam-web` is the browser admin portal for the Go `iam-service`. It has **no
database and no business logic of its own** — it is a presentation layer that
calls the same Connect-RPC API you already build on the backend, and renders the
results as tables, forms, and modals.

```
Your browser  ──HTTP/Connect-RPC──►  iam-service (:4000)  ──►  Postgres
   (iam-web, Next.js)                  (the Go backend you know)
```

The proto contract in `proto/iam/v1` is the boundary. The frontend imports
**generated** TypeScript clients from those same protos (`@vtuanjsorg/api-client`),
exactly like the Go side imports generated Go stubs. There is no hand-written
HTTP/fetch code.

## Reading order

Read these in order the first time. Each builds on the last.

1. **[01 — Mental model](01-mental-model.md)** — what a browser app actually is,
   what React/components/hooks are, and the backend analogies that make them click.
2. **[02 — Project structure](02-project-structure.md)** — a guided tour of the
   directory tree: what every folder is for and where to look for things.
3. **[03 — How a page loads](03-request-lifecycle.md)** — the lifecycle from URL to
   pixels: routing, providers, the auth guard, and the login/token flow.
4. **[04 — Talking to the backend](04-data-fetching.md)** — connect-query queries
   and mutations, cache invalidation, errors, and the replication-lag trick.
5. **[05 — Anatomy of a feature](05-anatomy-of-a-feature.md)** — the `users` feature
   read end to end, file by file. This is the template every screen follows.
6. **[06 — UI, styling, and i18n](06-ui-styling-i18n.md)** — Ant Design, the design
   system, SCSS tokens, and translations.
7. **[07 — Maintenance recipes](07-recipes.md)** — step-by-step for the common
   changes: add a column, add a form field, add a whole page, debug a failing call.
8. **[08 — Glossary](08-glossary.md)** — a backend → frontend term cheat sheet.
9. **[09 — Which hook, when](09-hooks-decision-guide.md)** — a decision guide for
   `useState`/`useEffect`/`useCallback`/`useMemo`/`useRef`, plus a full case study
   of a real bug this codebase hit from using the wrong one.

## The one-paragraph summary

A **page** (`page.tsx`) is a thin shell that calls one **hook**
(`use<Feature>`). The hook owns all the logic: it fetches data with
`useQuery`, changes data with `useMutation`, and holds UI state (which modal is
open, which page of the table). It returns a plain object that the page spreads
into **Ant Design** components (`Table`, `Modal`, `Form`). Data goes to and from
the backend through generated **connect-query** clients — never raw `fetch`.
That's 90% of the app. Everything else is variations on this shape.

## Authoritative references (when this guide and the code disagree, trust these)

- `apps/iam-web/CLAUDE.md` — the contributor rulebook (conventions, provider
  order, the full module map).
- `apps/iam-web/README.md` — quickstart, ports, route tree.
- `.claude/rules/web-ts-style.md` — the enforced TS/React style rules.

This guide explains the *why* behind those documents; they remain the source of
truth for the *what*.
