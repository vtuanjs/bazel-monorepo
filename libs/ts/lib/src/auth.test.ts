import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it } from "vitest";

import {
  accessTokenKey,
  clearToken,
  getToken,
  hasValidSession,
  isAuthenticated,
  isTokenExpiringSoon,
  sessionExpiresKey,
  setSessionExpires,
  setToken,
  setTokenExpires,
  userInfoKey,
  useAuth,
} from "./auth";

// clearToken resets both the in-memory access token and localStorage, so it's
// the right reset between tests (the access token is a module-level variable).
describe("auth token storage", () => {
  beforeEach(() => clearToken());
  afterEach(() => clearToken());

  it("round-trips the access token in memory", () => {
    expect(getToken()).toBeNull();
    setToken("abc123");
    expect(getToken()).toBe("abc123");
    // With persistence off (default), the token is never written to storage.
    expect(window.localStorage.getItem(accessTokenKey())).toBeNull();
  });

  it("stores the session expiry flag in localStorage", () => {
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    expect(window.localStorage.getItem(sessionExpiresKey())).toBeTruthy();
  });

  it("clearToken removes the access token, session flag, and user info", () => {
    setToken("abc123");
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    window.localStorage.setItem(userInfoKey(), '{"id":"u1"}');
    clearToken();
    expect(getToken()).toBeNull();
    expect(window.localStorage.getItem(sessionExpiresKey())).toBeNull();
    expect(window.localStorage.getItem(userInfoKey())).toBeNull();
  });
});


describe("hasValidSession", () => {
  beforeEach(() => clearToken());

  it("is false when no session flag is stored", () => {
    expect(hasValidSession()).toBe(false);
  });

  it("is true when the session flag is in the future", () => {
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    expect(hasValidSession()).toBe(true);
  });

  it("is false when the session flag has passed", () => {
    setSessionExpires(BigInt(Date.now() - 1_000));
    expect(hasValidSession()).toBe(false);
  });
});

describe("isAuthenticated", () => {
  beforeEach(() => clearToken());

  it("is false when nothing is stored", () => {
    expect(isAuthenticated()).toBe(false);
  });

  it("is true when the access token exists and its expiry is in the future", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    expect(isAuthenticated()).toBe(true);
  });

  it("treats an access token without stored expiry as valid", () => {
    setToken("t");
    expect(isAuthenticated()).toBe(true);
  });

  it("stays authenticated when the access token expired but the session is still valid", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    expect(isAuthenticated()).toBe(true);
  });

  it("is authenticated on reload (no in-memory token) while the session is valid", () => {
    // Simulates a fresh reload: memory is empty, only the session flag survives.
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    expect(getToken()).toBeNull();
    expect(isAuthenticated()).toBe(true);
  });

  it("is false when both the access token and session have expired", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    setSessionExpires(BigInt(Date.now() - 1_000));
    expect(isAuthenticated()).toBe(false);
  });

  it("is false when the access token expired and no session flag is stored", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    expect(isAuthenticated()).toBe(false);
  });
});

describe("isTokenExpiringSoon", () => {
  beforeEach(() => clearToken());

  it("is false when no token is stored", () => {
    expect(isTokenExpiringSoon()).toBe(false);
  });

  it("is false when no expiry is stored", () => {
    setToken("t");
    expect(isTokenExpiringSoon()).toBe(false);
  });

  it("is true when the token expires within 30 seconds", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() + 15_000));
    expect(isTokenExpiringSoon()).toBe(true);
  });

  it("is false when the token expires in more than 30 seconds", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    expect(isTokenExpiringSoon()).toBe(false);
  });

  it("is true when the token is already expired", () => {
    setToken("t");
    setTokenExpires(BigInt(Date.now() - 60_000));
    expect(isTokenExpiringSoon()).toBe(true);
  });
});

describe("useAuth", () => {
  beforeEach(() => clearToken());

  it("reports an unauthenticated session when nothing is stored", () => {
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

  it("logout clears state and flips the session to unauthenticated", () => {
    setToken("my-token");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));

    const { result } = renderHook(() => useAuth());
    expect(result.current.isAuthenticated).toBe(true);

    act(() => {
      result.current.logout();
    });

    expect(result.current.token).toBeNull();
    expect(result.current.isAuthenticated).toBe(false);
    expect(getToken()).toBeNull();
    expect(hasValidSession()).toBe(false);
  });
});
