import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it } from "vitest";

import {
  clearToken,
  getRefreshToken,
  getToken,
  isAuthenticated,
  isTokenExpiringSoon,
  REFRESH_EXPIRES_KEY,
  REFRESH_KEY,
  setRefreshToken,
  setRefreshTokenExpires,
  setToken,
  setTokenExpires,
  TOKEN_EXPIRES_KEY,
  TOKEN_KEY,
  USER_INFO_KEY,
  useAuth,
} from "./auth";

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

  it("stores token expiry as a string", () => {
    setTokenExpires(BigInt(Date.now() + 3600_000));
    expect(window.localStorage.getItem(TOKEN_EXPIRES_KEY)).toBeTruthy();
  });

  it("clearToken removes tokens, expiry, and user info", () => {
    setToken("abc123");
    setRefreshToken("refresh-xyz");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    setRefreshTokenExpires(BigInt(Date.now() + 7 * 86_400_000));
    window.localStorage.setItem(USER_INFO_KEY, '{"id":"u1"}');
    clearToken();
    expect(getToken()).toBeNull();
    expect(getRefreshToken()).toBeNull();
    expect(window.localStorage.getItem(TOKEN_EXPIRES_KEY)).toBeNull();
    expect(window.localStorage.getItem(REFRESH_EXPIRES_KEY)).toBeNull();
    expect(window.localStorage.getItem(USER_INFO_KEY)).toBeNull();
  });
});

describe("isAuthenticated", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("is false when no token is stored", () => {
    expect(isAuthenticated()).toBe(false);
  });

  it("is true when token exists and expiry is in the future", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    expect(isAuthenticated()).toBe(true);
  });

  it("is false when token exists and expiry is in the past", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    expect(isAuthenticated()).toBe(false);
  });

  it("treats a token without stored expiry as valid", () => {
    setToken("t");
    expect(isAuthenticated()).toBe(true);
  });

  it("stays authenticated when the access token expired but the refresh token is still valid", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    setRefreshToken("refresh-xyz");
    setRefreshTokenExpires(BigInt(Date.now() + 7 * 86_400_000));
    expect(isAuthenticated()).toBe(true);
  });

  it("is false when both the access and refresh tokens have expired", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    setRefreshToken("refresh-xyz");
    setRefreshTokenExpires(BigInt(Date.now() - 1_000));
    expect(isAuthenticated()).toBe(false);
  });

  it("is false when the access token expired and no refresh token is stored", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    expect(isAuthenticated()).toBe(false);
  });
});

describe("isTokenExpiringSoon", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("is false when no token is stored", () => {
    expect(isTokenExpiringSoon()).toBe(false);
  });

  it("is false when no expiry is stored", () => {
    setToken("t");
    expect(isTokenExpiringSoon()).toBe(false);
  });

  it("is true when token expires within 30 seconds", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() + 15_000));
    expect(isTokenExpiringSoon()).toBe(true);
  });

  it("is false when token expires in more than 30 seconds", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    expect(isTokenExpiringSoon()).toBe(false);
  });

  it("is true when token is already expired", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    expect(isTokenExpiringSoon()).toBe(true);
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
    setToken("my-token");
    setTokenExpires(BigInt(Date.now() + 3600_000));

    const { result } = renderHook(() => useAuth());
    expect(result.current.token).toBe("my-token");
    expect(result.current.isAuthenticated).toBe(true);
  });

  it("logout clears tokens and flips the session to unauthenticated", () => {
    setToken("my-token");
    setTokenExpires(BigInt(Date.now() + 3600_000));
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
