/**
 * Design tokens — the single source of truth for brand values used by the
 * Ant Design theme (JS) and mirrored as CSS custom properties for SCSS
 * (`apps/<app>/src/styles/globals.scss`). Keep the two in sync.
 *
 * Color tokens are concrete hex values (not `var(--…)`) because Ant Design's
 * cssinjs engine derives the 10-step palette (hover/active/bg/border) from the
 * base color at runtime and cannot do that from a CSS variable.
 */
export const colors = {
  primary: "#1677ff",
  success: "#52c41a",
  warning: "#faad14",
  error: "#ff4d4f",
  info: "#1677ff",
} as const;

export const radius = {
  sm: 4,
  md: 6,
  lg: 8,
} as const;

/** Vertical rhythm / spacing scale (px). */
export const spacing = {
  xs: 8,
  sm: 12,
  md: 16,
  lg: 24,
  xl: 32,
} as const;

/** Fixed layout dimensions shared between the AntD theme and SCSS. */
export const layout = {
  headerHeight: 64,
  siderWidth: 240,
} as const;

export const fontSizeBase = 14;
