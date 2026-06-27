import type { UnaryRequest } from "@connectrpc/connect";
import { describe, expect, it, vi } from "vitest";

import { contextInterceptor, uuidv7 } from "./context-headers";

function makeRequest(): UnaryRequest {
  return {
    header: new Headers(),
    service: { typeName: "iam.v1.UserService" },
    method: { name: "ListUsers" },
  } as unknown as UnaryRequest;
}

describe("uuidv7", () => {
  it("produces a valid version-7 UUID", () => {
    const id = uuidv7();
    expect(id).toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
    );
  });

  it("produces unique values", () => {
    expect(uuidv7()).not.toBe(uuidv7());
  });

  it("is time-ordered (later UUIDs sort after earlier ones)", () => {
    const first = uuidv7();
    vi.useFakeTimers();
    vi.setSystemTime(Date.now() + 1000);
    const later = uuidv7();
    vi.useRealTimers();
    expect(later > first).toBe(true);
  });
});

describe("contextInterceptor", () => {
  it("sets X-Locale, X-Tz, and X-Request-Id headers", async () => {
    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await contextInterceptor(next)(req);

    expect(req.header.get("X-Locale")).toBe("en");
    expect(req.header.get("X-Tz")).toMatch(/^-?\d+(\.\d+)?$/);
    expect(req.header.get("X-Request-Id")).toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
    );
    expect(next).toHaveBeenCalledWith(req);
  });

  it("reads the locale from the URL's first path segment", async () => {
    const original = window.location.pathname;
    window.history.pushState({}, "", "/vi/dashboard");
    const req = makeRequest();

    await contextInterceptor(vi.fn(async (r) => r))(req);

    expect(req.header.get("X-Locale")).toBe("vi");
    window.history.pushState({}, "", original);
  });

  it("preserves a caller-supplied X-Request-Id", async () => {
    const req = makeRequest();
    req.header.set("X-Request-Id", "caller-provided");

    await contextInterceptor(vi.fn(async (r) => r))(req);

    expect(req.header.get("X-Request-Id")).toBe("caller-provided");
  });
});
