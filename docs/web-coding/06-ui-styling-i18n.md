# 06 — UI, styling, and i18n

This chapter covers the visible layer: the component library, the design-system
boundary, how styling/theming works, and translations. You won't write much raw
CSS — the system is built so you mostly compose existing pieces.

## Ant Design (AntD) — the component library

**Ant Design 5** (`antd`) is a ready-made library of admin-UI components:
`Button`, `Table`, `Modal`, `Drawer`, `Form`, `Input`, `Select`, `Tabs`, `Space`,
`Typography`, etc. Instead of building a table from scratch, you configure
`<Table columns={...} dataSource={...} pagination={...} />`. Think of AntD as a
batteries-included UI SDK; most screens are assembled almost entirely from it.

A few AntD conventions that trip up newcomers:

- **Popups via `App.useApp()`, not statics.** To show a toast or confirm dialog,
  do `const { message } = App.useApp();` then `message.success("...")`. **Never**
  `import { message } from "antd"` and call it statically — the static version
  isn't wired to the app's theme/context. This is enforced; you'll see
  `App.useApp()` in every hook that shows feedback.
- **Forms** are managed by a `Form` instance (`Form.useForm()`), with
  `<Form.Item name=… rules=…>` for fields and declarative validation. See the
  modal walkthrough in chapter 05.
- **Tables** take `columns` (definitions, often from a `buildXColumns` helper),
  `dataSource` (the rows), `rowKey` (which field is the unique id), and a
  `pagination` object.
- **Icons** come from `@ant-design/icons` (`<PlusOutlined />`, `<EyeOutlined />`).

## The design-system boundary

There are **three tiers** of reusable UI, by ownership. Respect the boundary when
deciding where to put something:

1. **`@vtuanjsorg/ui`** (`libs/ts/ui`) — **generic, app-agnostic** primitives that
   wrap AntD, plus the shared theme. Reach for these before hand-rolling:
   - `StatusTag` — a `Tag` colored by a semantic `tone` (`success`/`error`/…).
   - `ConfirmButton` — a `Button` with a built-in "are you sure?" `Popconfirm`.
   - `ErrorResult` — renders a thrown error as an AntD `Result`.
   - `Loader` — a centered spinner (`<Loader fullHeight />`).
   - `Search` — a debounced search input.
   - `cn()` — a classnames helper for conditional CSS classes.
   - `baseTheme` + design tokens.

   **Constraint:** this lib must stay app-agnostic — it may **not** import from
   `@/…` or use `next-intl`. It's shared across future apps.

2. **`@/components/common`** (this app) — **app-specific reusable components**.
   These *may* use translations and app context:
   - `PageCard` — the standard list/detail card (title + right-aligned action).
   - `FilterForm` — the inline search/reset/reload bar above tables.
   - `TableWithError` — a `Table` preceded by an error `Alert` when the query fails.
   - `buildActionColumn` — builds an edit/delete actions column on `ConfirmButton`.

3. **`@/hooks`** (this app) — app-specific reusable **hooks** (`usePageMeta`,
   `useFormModal`, `useListPageState`, `useFreshOverrides`).

**Boundary rule:** components come from `@/components/common`, hooks from
`@/hooks`; don't re-export one through the other's barrel. Generic enough for any
app → `@vtuanjsorg/ui`. Specific to iam-web → `@/`.

## The app shell — `AppLayout`

`@/components/AppLayout` is the frame around every `(private)` page: the **Header**
(top bar with the user dropdown) and the **Sidebar** (navigation menu). It's
rendered once by `(private)/layout.tsx` and reads `useCommon()` to know which menu
item to highlight and what breadcrumbs to show. You set those from a page with
`usePageMeta("users", [{ title: ... }])` — don't poke `useCommon()` directly from
pages.

It is **not** a reusable building block — it's the one shell, consumed only by the
private layout.

## Styling: theme + tokens + SCSS modules

There is **no Tailwind** and no utility classes here. Styling has three levels:

### 1. The theme (colors, component defaults)

`src/theme/themeConfig.ts` exports the Ant Design theme object, extending the
shared `baseTheme` from `@vtuanjsorg/ui`. It's applied once via `<ConfigProvider
theme={themeConfig}>` in `providers.tsx`. Change app-wide colors/spacing defaults
here — **not** with inline `ConfigProvider` token props scattered around.

### 2. Design tokens (CSS variables)

Tokens are named design constants (spacing, colors, radius). They're defined once
in `@vtuanjsorg/ui` (`theme/tokens.ts`, as JS) and **mirrored** as CSS variables in
`src/styles/tokens.scss`:

```scss
:root {
  --space-lg: 24px;
  --color-border: #e5e7eb;
  /* ... */
}
```

If you add/change a token, update **both** the JS source and this SCSS mirror so
they stay in sync (the JS feeds AntD; the CSS feeds your stylesheets).

### 3. SCSS Modules (custom component styling)

When a component needs custom styling beyond AntD props, put it in a **co-located**
`*.module.scss` file and reference the tokens — never hard-coded hex:

```scss
/* styles.module.scss */
.card {
  padding: var(--space-lg);
  border: 1px solid var(--color-border);
}
```

```tsx
import styles from "./styles.module.scss";
<div className={styles.card}>…</div>
```

A **CSS Module** scopes class names locally — `styles.card` compiles to a unique
name so styles can't leak between components (no global-CSS collisions). This is
why `freshRow.module.scss` + `freshRowClassName` can safely define a `.fresh`
highlight without clashing with anything.

`src/styles/globals.scss` is the one global stylesheet, imported **exactly once**
in the root layout (base resets only).

**Summary of the styling decision tree:**
- Need a color/spacing default everywhere → theme (`themeConfig.ts`) or a token.
- Need to style one component → co-located `*.module.scss` using `var(--token)`.
- Need conditional classes → `cn()` from `@vtuanjsorg/ui`.
- Reaching for hard-coded hex or inline styles → stop; use a token.

## Internationalization (i18n) with next-intl

All user-facing text is **translated**, never hard-coded in JSX. The library is
`next-intl`.

- **Catalogs:** `locales/en.json` and `locales/vi.json` hold the strings as nested
  keys. `en.json` is the **typed source of truth** (`global.d.ts` derives the key
  type from it, so `t("...")` is autocompleted and type-checked).
- **Usage:** in a component, `const t = useTranslations();` then `t("Users.Role")`.
  Keys are namespaced by area (`Common.*`, `Nav.*`, `Users.*`, `Auth.*`). You can
  also scope: `useTranslations("Common")` then `t("Search")`.
- **Locales:** `en` is the default (no URL prefix); `vi` is prefixed (`/vi/...`).
  The `[locale]` route segment + `middleware.ts` handle the routing.
- **Missing keys are permissive:** if a key isn't in the JSON yet, next-intl
  returns the key string instead of crashing. So you can write `t("Users.NewThing")`
  immediately and add the translation later — but **do** add it to both JSON files
  before shipping so users see real text.

**Practical rule:** any string a user reads goes through `t("...")`. Adding text =
add the key to `locales/en.json` and `locales/vi.json`, then use `t("Your.Key")`.

## Test hooks: `data-testid`

When you build or change UI, add `data-testid` attributes so the Playwright
browser tests have stable selectors that don't break when AntD changes its
internal CSS classes. Required anchors (from the style rule):

| Element | Example |
|---|---|
| Page root | `data-testid="users-page"` |
| Table/list | `data-testid="users-table"` |
| Modal/drawer | `data-testid="register-user-modal"` |
| Key action buttons | `data-testid="users-register-button"` |

Name them `kebab-case` matching the feature. For plain `<button>`/`<input>` already
reachable by role, a testid is optional.

Next: the recipes — concrete step-by-step for the changes you'll actually make.
