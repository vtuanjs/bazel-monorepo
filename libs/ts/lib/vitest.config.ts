import { fileURLToPath } from "node:url";

import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  resolve: {
    // `@vtuanjsorg/api-client` ships raw .ts (its package "main" is
    // src/index.ts), which Vite won't load from node_modules — alias it to the
    // source (the package lives at libs/tsbuf) so it resolves both locally and
    // in Bazel runfiles.
    alias: {
      "@vtuanjsorg/api-client": fileURLToPath(
        new URL("../../tsbuf/src/index.ts", import.meta.url),
      ),
    },
  },
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: ["./src/test-setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    css: false,
    // Inline the aliased workspace TS so Vite (not Node's native ESM loader)
    // transforms it under Bazel runfiles.
    server: { deps: { inline: [/@vtuanjsorg\//] } },
  },
});
