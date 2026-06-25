const withNextIntl = require("next-intl/plugin")("./src/i18n.ts");

/** @type {import('next').NextConfig} */
const nextConfig = {
  output: "standalone",
  transpilePackages: [
    "@vtuanjsorg/ui",
    "@vtuanjsorg/lib",
    "@vtuanjsorg/hooks",
    "@vtuanjsorg/components",
    "@vtuanjsorg/api-client",
  ],
  // TypeScript type-checking runs via `pnpm typecheck` locally and in CI.
  // Disabling here prevents Next.js from writing to tsconfig.json during
  // the Bazel build (the TS checker worker is the only thing that does so).
  typescript: { ignoreBuildErrors: true },
};

module.exports = withNextIntl(nextConfig);
