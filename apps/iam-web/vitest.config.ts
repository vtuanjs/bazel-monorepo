import { fileURLToPath } from "node:url";

import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  resolve: {
    // `@/*` maps to src/* (matches tsconfig paths). `@vtuanjsorg/api-client`
    // ships raw .ts (its package "main" is src/index.ts), which Vite won't load
    // from node_modules — alias it to the source (the package lives at
    // libs/tsbuf, matching the tsconfig path) so it resolves both locally and
    // in Bazel runfiles.
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
      "@vtuanjsorg/api-client": fileURLToPath(
        new URL("../../libs/tsbuf/src/index.ts", import.meta.url),
      ),
      "@vtuanjsorg/ui": fileURLToPath(
        new URL("../../libs/ts/ui/src/index.ts", import.meta.url),
      ),
    },
  },
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    css: false,
    // Transform the aliased workspace TS rather than externalizing it.
    server: { deps: { inline: [/@vtuanjsorg\//] } },
  },
});
