import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  ACCESS_TOKEN_EXPIRES_KEY,
  ACCESS_TOKEN_KEY,
  clearToken,
  getToken,
  hasValidSession,
  hydrateAccessToken,
  isAuthenticated,
  isTokenExpiringSoon,
  SESSION_EXPIRES_KEY,
  setSessionExpires,
  setToken,
  setTokenExpires,
  USER_INFO_KEY,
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
    expect(window.localStorage.getItem(ACCESS_TOKEN_KEY)).toBeNull();
  });

  it("stores the session expiry flag in localStorage", () => {
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    expect(window.localStorage.getItem(SESSION_EXPIRES_KEY)).toBeTruthy();
  });

  it("clearToken removes the access token, session flag, and user info", () => {
    setToken("abc123");
    setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));
    window.localStorage.setItem(USER_INFO_KEY, '{"id":"u1"}');
    clearToken();
    expect(getToken()).toBeNull();
    expect(window.localStorage.getItem(SESSION_EXPIRES_KEY)).toBeNull();
    expect(window.localStorage.getItem(USER_INFO_KEY)).toBeNull();
  });
});

// When NEXT_PUBLIC_PERSIST_ACCESS_TOKEN is enabled the token is also mirrored
// to localStorage and restored into memory on reload via hydrateAccessToken().
describe("access-token persistence (NEXT_PUBLIC_PERSIST_ACCESS_TOKEN)", () => {
  beforeEach(() => {
    clearToken();
    vi.stubEnv("NEXT_PUBLIC_PERSIST_ACCESS_TOKEN", "true");
  });
  afterEach(() => {
    vi.unstubAllEnvs();
    clearToken();
  });

  it("mirrors the token and expiry to localStorage when enabled", () => {
    setToken("abc123");
    setTokenExpires(BigInt(1_700_000_000_000));
    expect(window.localStorage.getItem(ACCESS_TOKEN_KEY)).toBe("abc123");
    expect(window.localStorage.getItem(ACCESS_TOKEN_EXPIRES_KEY)).toBe(
      "1700000000000",
    );
  });

  it("restores the token from localStorage into memory on hydrate (reload)", () => {
    const expiry = Date.now() + 3600_000;
    window.localStorage.setItem(ACCESS_TOKEN_KEY, "persisted-token");
    window.localStorage.setItem(ACCESS_TOKEN_EXPIRES_KEY, String(expiry));

    // Simulate a reload: memory is empty until we hydrate.
    expect(getToken()).toBeNull();
    hydrateAccessToken();

    expect(getToken()).toBe("persisted-token");
    expect(isTokenExpiringSoon()).toBe(false);
    expect(isAuthenticated()).toBe(true);
  });

  it("clearToken removes the persisted token and expiry", () => {
    setToken("abc123");
    setTokenExpires(BigInt(Date.now() + 3600_000));
    clearToken();
    expect(window.localStorage.getItem(ACCESS_TOKEN_KEY)).toBeNull();
    expect(window.localStorage.getItem(ACCESS_TOKEN_EXPIRES_KEY)).toBeNull();
  });

  it("does not hydrate when persistence is disabled", () => {
    window.localStorage.setItem(ACCESS_TOKEN_KEY, "persisted-token");
    vi.stubEnv("NEXT_PUBLIC_PERSIST_ACCESS_TOKEN", "false");
    hydrateAccessToken();
    expect(getToken()).toBeNull();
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
