import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it } from "vitest";

import {
  clearToken,
  getRefreshToken,
  getToken,
  isAuthenticated,
  REFRESH_KEY,
  setRefreshToken,
  setToken,
  TOKEN_KEY,
  useAuth,
} from "./auth";

/**
 * makeJwt builds a syntactically valid JWT (header.payload.signature) whose
 * payload base64url-encodes `claims`. Only the payload segment is meaningful to
 * the code under test; the header and signature are throwaway.
 */
function makeJwt(claims: Record<string, unknown>): string {
  const b64url = (obj: unknown): string =>
    Buffer.from(JSON.stringify(obj))
      .toString("base64")
      .replace(/\+/g, "-")
      .replace(/\//g, "_")
      .replace(/=+$/, "");
  return `${b64url({ alg: "HS256", typ: "JWT" })}.${b64url(claims)}.sig`;
}

describe("auth token storage", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });
  afterEach(() => {
    window.localStorage.clear();
  });

  it("round-trips the access token", () => {
    expect(getToken()).toBeNull();
    setToken("abc123");
    expect(getToken()).toBe("abc123");
    expect(window.localStorage.getItem(TOKEN_KEY)).toBe("abc123");
  });

  it("round-trips the refresh token", () => {
    expect(getRefreshToken()).toBeNull();
    setRefreshToken("refresh-xyz");
    expect(getRefreshToken()).toBe("refresh-xyz");
    expect(window.localStorage.getItem(REFRESH_KEY)).toBe("refresh-xyz");
  });

  it("clearToken removes both tokens", () => {
    setToken("abc123");
    setRefreshToken("refresh-xyz");
    clearToken();
    expect(getToken()).toBeNull();
    expect(getRefreshToken()).toBeNull();
  });
});

describe("isAuthenticated", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("is false when no token is stored", () => {
    expect(isAuthenticated()).toBe(false);
  });

  it("is true for a token whose exp is in the future", () => {
    const future = Math.floor(Date.now() / 1000) + 3600;
    setToken(makeJwt({ exp: future }));
    expect(isAuthenticated()).toBe(true);
  });

  it("is false for a token whose exp is in the past", () => {
    const past = Math.floor(Date.now() / 1000) - 60;
    setToken(makeJwt({ exp: past }));
    expect(isAuthenticated()).toBe(false);
  });

  it("treats a token without an exp claim as valid", () => {
    setToken(makeJwt({ sub: "user-1" }));
    expect(isAuthenticated()).toBe(true);
  });

  it("treats a malformed token (no payload segment) as valid", () => {
    // decodeJwtExp returns null for unparseable tokens, which isAuthenticated
    // treats the same as a missing exp claim.
    setToken("not-a-jwt");
    expect(isAuthenticated()).toBe(true);
  });

  it("treats a token with an unparseable payload as valid", () => {
    setToken("header.%%%notbase64json%%%.sig");
    expect(isAuthenticated()).toBe(true);
  });
});

describe("useAuth", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("reports an unauthenticated session when no token is stored", () => {
    const { result } = renderHook(() => useAuth());
    expect(result.current.token).toBeNull();
    expect(result.current.isAuthenticated).toBe(false);
  });

  it("reads the stored token and session validity on mount", () => {
    const future = Math.floor(Date.now() / 1000) + 3600;
    const token = makeJwt({ exp: future });
    setToken(token);

    const { result } = renderHook(() => useAuth());
    expect(result.current.token).toBe(token);
    expect(result.current.isAuthenticated).toBe(true);
  });

  it("logout clears tokens and flips the session to unauthenticated", () => {
    setToken(makeJwt({ exp: Math.floor(Date.now() / 1000) + 3600 }));
    setRefreshToken("refresh-xyz");

    const { result } = renderHook(() => useAuth());
    expect(result.current.isAuthenticated).toBe(true);

    act(() => {
      result.current.logout();
    });

    expect(result.current.token).toBeNull();
    expect(result.current.isAuthenticated).toBe(false);
    expect(getToken()).toBeNull();
    expect(getRefreshToken()).toBeNull();
  });
});
