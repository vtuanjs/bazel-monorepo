import { Code, ConnectError } from "@connectrpc/connect";
import type { UnaryRequest, UnaryResponse } from "@connectrpc/connect";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { refreshAccessToken } from "./refresh-token";

vi.mock("./refresh-token", () => ({
  refreshAccessToken: vi.fn(async () => null),
}));

import {
  clearToken,
  getToken,
  setSessionExpires,
  setToken,
  setTokenExpires,
} from "./auth";
import { authInterceptor, loggingInterceptor, resetRedirecting } from "./interceptors";

// A live session (the refresh cookie's mirrored expiry) is what licenses the
// interceptor to attempt a refresh; set it in tests that expect one.
const liveSession = () => setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));

function makeRequest(): UnaryRequest {
  return {
    header: new Headers(),
    service: { typeName: "iam.v1.UserService" },
    method: { name: "ListUsers" },
  } as unknown as UnaryRequest;
}

describe("authInterceptor", () => {
  beforeEach(() => {
    clearToken();
    vi.mocked(refreshAccessToken).mockReset().mockResolvedValue(null);
    resetRedirecting();
  });
  afterEach(() => {
    clearToken();
  });

  it("attaches a Bearer Authorization header when a token is stored", async () => {
    setToken("abc123");
    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await authInterceptor(next)(req);

    expect(req.header.get("Authorization")).toBe("Bearer abc123");
    expect(next).toHaveBeenCalledWith(req);
  });

  it("does not double-prefix a token that already starts with 'Bearer '", async () => {
    setToken("Bearer already-prefixed");
    const req = makeRequest();

    await authInterceptor(vi.fn(async (r) => r))(req);

    expect(req.header.get("Authorization")).toBe("Bearer already-prefixed");
  });

  it("leaves the request unauthenticated when no token is stored", async () => {
    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await authInterceptor(next)(req);

    expect(req.header.has("Authorization")).toBe(false);
    expect(next).toHaveBeenCalledWith(req);
  });

  it("clears token and redirects on Unauthenticated error", async () => {
    setToken("expired-token");
    const req = makeRequest();
    const err = new ConnectError("token expired", Code.Unauthenticated);

    Object.defineProperty(window, "location", {
      value: { href: "", origin: "http://localhost:3001" },
      writable: true,
      configurable: true,
    });

    await expect(
      authInterceptor(vi.fn(async () => { throw err; }))(req),
    ).rejects.toBe(err);

    expect(getToken()).toBeNull();
    // wms-web has no local login page — a dead session bounces to iam-web.
    expect(window.location.href).toContain("http://localhost:3000/login");
  });

  it("refreshes an expiring token before the request", async () => {
    liveSession();
    setToken("old-token");
    setTokenExpires(BigInt(Date.now() + 15_000));

    const newToken = "refreshed-token";
    vi.mocked(refreshAccessToken).mockImplementationOnce(async () => {
      setToken(newToken);
      return newToken;
    });

    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await authInterceptor(next)(req);

    expect(refreshAccessToken).toHaveBeenCalled();
    expect(req.header.get("Authorization")).toBe(`Bearer ${newToken}`);
  });

  it("redirects to login when refresh fails", async () => {
    liveSession();
    setToken("old-token");
    setTokenExpires(BigInt(Date.now() + 15_000));

    vi.mocked(refreshAccessToken).mockResolvedValueOnce(null);

    Object.defineProperty(window, "location", {
      value: { href: "", origin: "http://localhost:3001" },
      writable: true,
      configurable: true,
    });

    const req = makeRequest();
    await expect(
      authInterceptor(vi.fn(async (r) => r))(req),
    ).rejects.toThrow();

    // wms-web has no local login page — a dead session bounces to iam-web.
    expect(window.location.href).toContain("http://localhost:3000/login");
  });

  it("does not log out when a refresh fails transiently", async () => {
    liveSession();
    setToken("old-token");
    setTokenExpires(BigInt(Date.now() + 15_000));

    const transient = new ConnectError("upstream down", Code.Unavailable);
    vi.mocked(refreshAccessToken).mockRejectedValueOnce(transient);

    Object.defineProperty(window, "location", {
      value: { href: "", origin: "http://localhost:3001" },
      writable: true,
      configurable: true,
    });

    const req = makeRequest();
    await expect(
      authInterceptor(vi.fn(async (r) => r))(req),
    ).rejects.toBe(transient);

    // Session survives: no redirect, token untouched.
    expect(window.location.href).toBe("");
    expect(getToken()).toBe("old-token");
  });

  it("mints a token from the session when none is in memory (after reload)", async () => {
    // No in-memory access token (simulates a reload) but a live cookie session.
    liveSession();

    const newToken = "minted-token";
    vi.mocked(refreshAccessToken).mockImplementationOnce(async () => {
      setToken(newToken);
      return newToken;
    });

    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await authInterceptor(next)(req);

    expect(refreshAccessToken).toHaveBeenCalled();
    expect(req.header.get("Authorization")).toBe(`Bearer ${newToken}`);
  });

  it("does not refresh when there is no session (e.g. public/login calls)", async () => {
    // No token and no session flag: a pre-login call must pass through cleanly.
    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await authInterceptor(next)(req);

    expect(refreshAccessToken).not.toHaveBeenCalled();
    expect(req.header.has("Authorization")).toBe(false);
    expect(next).toHaveBeenCalledWith(req);
  });

  it("does not refresh when the token has plenty of time left", async () => {
    setToken("valid-token");
    setTokenExpires(BigInt(Date.now() + 3600_000));

    const req = makeRequest();
    const next = vi.fn(async (r) => r);

    await authInterceptor(next)(req);

    expect(refreshAccessToken).not.toHaveBeenCalled();
    expect(next).toHaveBeenCalled();
  });
});

describe("loggingInterceptor", () => {
  it("passes the response through and logs a success line", async () => {
    const debug = vi.spyOn(console, "debug").mockImplementation(() => {});
    const req = makeRequest();
    const response = { ok: true } as unknown as UnaryResponse;

    const res = await loggingInterceptor(vi.fn(async () => response))(req);

    expect(res).toBe(response);
    expect(debug).toHaveBeenCalledWith(
      expect.stringContaining("iam.v1.UserService/ListUsers ✓"),
    );
    debug.mockRestore();
  });

  it("logs and rethrows when the downstream call fails", async () => {
    const debug = vi.spyOn(console, "debug").mockImplementation(() => {});
    const req = makeRequest();
    const boom = new Error("boom");

    await expect(
      loggingInterceptor(vi.fn(async () => {
        throw boom;
      }))(req),
    ).rejects.toBe(boom);

    expect(debug).toHaveBeenCalledWith(
      expect.stringContaining("iam.v1.UserService/ListUsers ✗"),
      boom,
    );
    debug.mockRestore();
  });
});
