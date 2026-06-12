import { baseTheme } from "@vtuanjsorg/ui";
import type { ThemeConfig } from "antd";

/**
 * The iam-web Ant Design theme. Starts from the shared `baseTheme` and layers
 * app-specific overrides on top. Consumed by `ConfigProvider` in
 * `src/app/[locale]/providers.tsx`.
 */
export const themeConfig: ThemeConfig = {
  ...baseTheme,
  token: {
    ...baseTheme.token,
  },
  components: {
    ...baseTheme.components,
  },
};
