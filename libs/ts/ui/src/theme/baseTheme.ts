import type { ThemeConfig } from "antd";

import { colors, fontSizeBase, radius } from "./tokens";

/**
 * baseTheme is the shared Ant Design theme for every app in the monorepo.
 * Apps spread it into their own `themeConfig` and override as needed
 * (see `apps/iam-web/src/theme/themeConfig.ts`).
 */
export const baseTheme: ThemeConfig = {
  token: {
    fontSize: fontSizeBase,
    colorPrimary: colors.primary,
    colorSuccess: colors.success,
    colorWarning: colors.warning,
    colorError: colors.error,
    colorInfo: colors.info,
    borderRadius: radius.md,
    // Inter is loaded by the app; fall back to the system stack.
    fontFamily:
      'var(--font-sans, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif)',
  },
  components: {
    Button: {
      borderRadius: radius.sm,
      primaryShadow: "none",
    },
    Input: {
      borderRadius: radius.sm,
    },
    Select: {
      borderRadius: radius.sm,
    },
    DatePicker: {
      borderRadius: radius.sm,
    },
    Table: {
      borderRadius: radius.lg,
    },
    Card: {
      borderRadiusLG: radius.lg,
    },
  },
};
