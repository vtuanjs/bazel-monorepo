# apps/web

Next.js 14 web application for vtuanjsorg.

**Owner:** @vtuanjsorg/frontend

## Purpose

Customer-facing web UI built with Next.js 14 (App Router) and the shared `@vtuanjsorg/ui` component library.

## Local Development

```bash
# From repo root — start dependencies first
just deps

# Then start the dev server
cd apps/web && pnpm dev
# or via Justfile recipe:
just frontend-dev
```

The app will be available at http://localhost:3000.

## Build

```bash
cd apps/web && pnpm build
```

## Type-check

```bash
cd apps/web && pnpm typecheck
```

## Lint

```bash
cd apps/web && pnpm lint
```

