import { afterEach, describe, expect, it, vi } from "vitest";

import { config } from "./config";

afterEach(() => {
  vi.unstubAllEnvs();
});

describe("config.apiUrl", () => {
  it("falls back to localhost when unset", () => {
    vi.stubEnv("NEXT_PUBLIC_API_URL", "");
    expect(config.apiUrl).toBe("http://localhost:4000");
  });

  it("returns the configured URL", () => {
    vi.stubEnv("NEXT_PUBLIC_API_URL", "https://api.example.com");
    expect(config.apiUrl).toBe("https://api.example.com");
  });
});

describe("config.persistAccessToken", () => {
  it("is true only for the literal 'true'", () => {
    vi.stubEnv("NEXT_PUBLIC_PERSIST_ACCESS_TOKEN", "true");
    expect(config.persistAccessToken).toBe(true);
  });

  it("is false otherwise", () => {
    vi.stubEnv("NEXT_PUBLIC_PERSIST_ACCESS_TOKEN", "");
    expect(config.persistAccessToken).toBe(false);
    vi.stubEnv("NEXT_PUBLIC_PERSIST_ACCESS_TOKEN", "false");
    expect(config.persistAccessToken).toBe(false);
  });
});

describe("config.allowedCallbackOrigins", () => {
  it("is empty when the env var is unset", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "");
    expect(config.allowedCallbackOrigins).toEqual([]);
  });

  it("splits, trims, and drops blanks", () => {
    vi.stubEnv(
      "NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS",
      " https://a.example.com , https://b.example.com ,",
    );
    expect(config.allowedCallbackOrigins).toEqual([
      "https://a.example.com",
      "https://b.example.com",
    ]);
  });
});

describe("config.isProduction", () => {
  it("reflects NODE_ENV", () => {
    vi.stubEnv("NODE_ENV", "production");
    expect(config.isProduction).toBe(true);
    vi.stubEnv("NODE_ENV", "development");
    expect(config.isProduction).toBe(false);
  });
});
