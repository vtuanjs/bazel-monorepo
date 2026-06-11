import * as matchers from "@testing-library/jest-dom/matchers";
import { cleanup } from "@testing-library/react";
import { afterEach, expect } from "vitest";

// Register jest-dom matchers (toBeInTheDocument, toHaveTextContent, ...).
// We extend manually rather than importing "@testing-library/jest-dom/vitest"
// so the `vitest` import resolves from the top-level node_modules — under
// Bazel's strict (pnpm-style) layout jest-dom cannot see vitest from its own
// isolated store.
expect.extend(matchers);

// Unmount React trees between tests so DOM state never leaks across tests.
afterEach(() => {
  cleanup();
});
