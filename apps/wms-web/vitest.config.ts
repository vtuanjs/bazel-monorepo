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
      "@vtuanjsorg/lib": fileURLToPath(
        new URL("../../libs/ts/lib/src/index.ts", import.meta.url),
      ),
      "@vtuanjsorg/hooks": fileURLToPath(
        new URL("../../libs/ts/hooks/src/index.ts", import.meta.url),
      ),
      "@vtuanjsorg/components": fileURLToPath(
        new URL("../../libs/ts/components/src/index.ts", import.meta.url),
      ),
      // `next` ships no `exports` map, so the extensionless `next/navigation`
      // subpath (imported by next-intl's ESM build) only resolves via CJS
      // extension-adding. That works outside Bazel (next-intl is externalized to
      // Node's CJS resolver) but fails under Bazel runfiles, where Vite's strict
      // ESM resolver processes next-intl. Pin the explicit file so it resolves
      // in both. (The alias matcher is exact, so `next/navigation-types` is safe.)
      "next/navigation": "next/navigation.js",
    },
  },
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    css: false,
    // Transform the aliased workspace TS rather than externalizing it. next-intl
    // is inlined too so Vite (not Node's native ESM loader) processes its dist
    // and applies the `next/navigation` alias above — otherwise its extensionless
    // `next/navigation` import fails to resolve under Bazel runfiles.
    server: { deps: { inline: [/@vtuanjsorg\//, /next-intl/] } },
  },
});
