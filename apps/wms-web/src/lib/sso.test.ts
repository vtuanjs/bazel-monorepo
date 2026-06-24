import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { buildIamLoginUrl } from "./sso";

describe("buildIamLoginUrl", () => {
  beforeEach(() => {
    Object.defineProperty(window, "location", {
      value: { origin: "http://localhost:3001", href: "" },
      writable: true,
      configurable: true,
    });
  });
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it("targets the configured iam-web origin with a callback back to /callback", () => {
    vi.stubEnv("NEXT_PUBLIC_IAM_WEB_URL", "https://iam.example.com");

    const url = new URL(buildIamLoginUrl());

    expect(url.origin).toBe("https://iam.example.com");
    expect(url.pathname).toBe("/login");
    expect(url.searchParams.get("callbackUrl")).toBe(
      "http://localhost:3001/callback",
    );
  });

  it("falls back to the default iam-web origin when the env is unset", () => {
    const url = new URL(buildIamLoginUrl());
    expect(url.origin).toBe("http://localhost:3000");
    expect(url.searchParams.get("callbackUrl")).toBe(
      "http://localhost:3001/callback",
    );
  });
});
