import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
} from "vitest";

import {
  accessTokenExpiresKey,
  accessTokenKey,
  clearToken,
  getToken,
  hydrateAccessToken,
  isAuthenticated,
  isTokenExpiringSoon,
  setToken,
  setTokenExpires,
} from "./auth";
import { configureWeb, webRuntime } from "./runtime-config";

describe("access-token persistence", () => {
  let origConfig: ReturnType<typeof webRuntime>;

  beforeAll(() => {
    origConfig = { ...webRuntime() };
    configureWeb({ ...origConfig, persistAccessToken: true });
  });

  afterAll(() => {
    configureWeb(origConfig);
  });

  beforeEach(() => clearToken());
  afterEach(() => clearToken());

  it("mirrors the token and expiry to localStorage when enabled", () => {
    setToken("abc123");
    setTokenExpires(BigInt(1_700_000_000_000));
    expect(window.localStorage.getItem(accessTokenKey())).toBe("abc123");
    expect(window.localStorage.getItem(accessTokenExpiresKey())).toBe(
      "1700000000000",
    );
  });

  it("restores the token from localStorage into memory on hydrate (reload)", () => {
    const expiry = Date.now() + 3600_000;
    window.localStorage.setItem(accessTokenKey(), "persisted-token");
    window.localStorage.setItem(accessTokenExpiresKey(), String(expiry));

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
    expect(window.localStorage.getItem(accessTokenKey())).toBeNull();
    expect(window.localStorage.getItem(accessTokenExpiresKey())).toBeNull();
  });
});
