import { afterEach, describe, expect, it, vi } from "vitest";

import { buildCodeRedirect, isAllowedCallbackUrl, isInternalPath } from "./callback-url";

afterEach(() => {
  vi.unstubAllEnvs();
});

describe("isInternalPath", () => {
  it("accepts a same-origin relative path", () => {
    expect(isInternalPath("/users")).toBe(true);
    expect(isInternalPath("/users?tab=active")).toBe(true);
  });

  it("rejects null, absolute, and protocol-relative URLs", () => {
    expect(isInternalPath(null)).toBe(false);
    expect(isInternalPath("https://evil.com")).toBe(false);
    expect(isInternalPath("//evil.com")).toBe(false);
    expect(isInternalPath("users")).toBe(false);
  });
});

describe("isAllowedCallbackUrl", () => {
  it("allows any http(s) url when the allowlist is empty", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "");
    expect(isAllowedCallbackUrl("https://a.example.com/cb")).toBe(true);
    expect(isAllowedCallbackUrl("http://anything.example.org/x")).toBe(true);
  });

  it("still rejects relative paths and bad schemes when the allowlist is empty", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "");
    expect(isAllowedCallbackUrl("/users")).toBe(false);
    expect(isAllowedCallbackUrl("javascript:alert(1)")).toBe(false);
    expect(isAllowedCallbackUrl(null)).toBe(false);
  });

  it("accepts an allowlisted origin regardless of path/query", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "https://a.example.com");
    expect(isAllowedCallbackUrl("https://a.example.com/token?x=1")).toBe(true);
  });

  it("rejects an origin not on the allowlist", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "https://a.example.com");
    expect(isAllowedCallbackUrl("https://evil.com/cb")).toBe(false);
  });

  it("matches on exact origin, not substring (port and host)", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "https://a.example.com");
    expect(isAllowedCallbackUrl("https://a.example.com.evil.com/cb")).toBe(false);
    expect(isAllowedCallbackUrl("https://a.example.com:8443/cb")).toBe(false);
  });

  it("rejects null, relative paths, and non-http(s) schemes", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "https://a.example.com");
    expect(isAllowedCallbackUrl(null)).toBe(false);
    expect(isAllowedCallbackUrl("/users")).toBe(false);
    expect(isAllowedCallbackUrl("javascript:alert(1)")).toBe(false);
  });

  it("honors http origins when explicitly allowlisted (local dev)", () => {
    vi.stubEnv("NEXT_PUBLIC_ALLOWED_CALLBACK_ORIGINS", "http://localhost:3001");
    expect(isAllowedCallbackUrl("http://localhost:3001/token")).toBe(true);
  });
});

describe("buildCodeRedirect", () => {
  it("appends code to a plain callback URL", () => {
    expect(buildCodeRedirect("https://a.example.com/cb", "abc")).toBe(
      "https://a.example.com/cb?code=abc",
    );
  });

  it("preserves existing query params passed by the caller", () => {
    const out = buildCodeRedirect("https://a.example.com/cb?state=xyz&next=/home", "abc");
    const url = new URL(out);
    expect(url.searchParams.get("state")).toBe("xyz");
    expect(url.searchParams.get("next")).toBe("/home");
    expect(url.searchParams.get("code")).toBe("abc");
  });

  it("overwrites any pre-existing code param", () => {
    const out = buildCodeRedirect("https://a.example.com/cb?code=stale", "fresh");
    expect(new URL(out).searchParams.get("code")).toBe("fresh");
  });
});
