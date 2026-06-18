import { Code, ConnectError } from "@connectrpc/connect";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// generateToken is the only client method refreshAccessToken calls; stub the
// Connect client so we control its outcome without a real transport.
const generateToken = vi.fn();
vi.mock("@connectrpc/connect", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@connectrpc/connect")>();
  return { ...actual, createClient: () => ({ generateToken }) };
});
vi.mock("@connectrpc/connect-web", () => ({
  createConnectTransport: () => ({}),
}));
// AuthService is only handed to the (mocked) createClient, so a stub suffices —
// and avoids resolving the generated api-client package in the test runner.
vi.mock("@vtuanjsorg/api-client", () => ({ AuthService: {} }));

import {
  getRefreshToken,
  getToken,
  setRefreshToken,
  setToken,
  setTokenExpires,
} from "./auth";
import { refreshAccessToken } from "./refresh-token";

describe("refreshAccessToken", () => {
  beforeEach(() => {
    window.localStorage.clear();
    generateToken.mockReset();
  });
  afterEach(() => {
    window.localStorage.clear();
  });

  it("returns null without calling the server when no refresh token is stored", async () => {
    expect(await refreshAccessToken()).toBeNull();
    expect(generateToken).not.toHaveBeenCalled();
  });

  it("persists the rotated token pair on success", async () => {
    setRefreshToken("refresh-old");
    generateToken.mockResolvedValueOnce({
      accessToken: "access-new",
      accessTokenExpiresAt: BigInt(Date.now() + 900_000),
      refreshToken: "refresh-new",
      refreshTokenExpiresAt: BigInt(Date.now() + 7 * 86_400_000),
    });

    expect(await refreshAccessToken()).toBe("access-new");
    expect(getToken()).toBe("access-new");
    expect(getRefreshToken()).toBe("refresh-new");
  });

  it("clears the session on a genuine auth rejection", async () => {
    setToken("access-old");
    setTokenExpires(BigInt(Date.now() + 15_000));
    setRefreshToken("refresh-old");
    generateToken.mockRejectedValueOnce(
      new ConnectError("invalid refresh token", Code.Unauthenticated),
    );

    expect(await refreshAccessToken()).toBeNull();
    expect(getToken()).toBeNull();
    expect(getRefreshToken()).toBeNull();
  });

  it("skips the network call when the token is already fresh (another tab refreshed)", async () => {
    // A still-valid access token means a concurrent tab already rotated it
    // while we waited on the lock — no need to hit the server again.
    setToken("access-fresh");
    setTokenExpires(BigInt(Date.now() + 900_000));
    setRefreshToken("refresh-old");

    expect(await refreshAccessToken()).toBe("access-fresh");
    expect(generateToken).not.toHaveBeenCalled();
  });

  it("keeps the session and rethrows on a transient failure", async () => {
    setToken("access-old");
    setTokenExpires(BigInt(Date.now() + 15_000));
    setRefreshToken("refresh-old");
    generateToken.mockRejectedValueOnce(
      new ConnectError("upstream down", Code.Unavailable),
    );

    await expect(refreshAccessToken()).rejects.toThrow();
    // Tokens survive so a later attempt can recover.
    expect(getToken()).toBe("access-old");
    expect(getRefreshToken()).toBe("refresh-old");
  });

  it("serializes the refresh through a Web Lock when available", async () => {
    const request = vi.fn(
      (_name: string, fn: () => Promise<unknown>) => fn(),
    );
    vi.stubGlobal("navigator", { locks: { request } });

    setRefreshToken("refresh-old");
    generateToken.mockResolvedValueOnce({
      accessToken: "access-new",
      accessTokenExpiresAt: BigInt(Date.now() + 900_000),
      refreshToken: "refresh-new",
      refreshTokenExpiresAt: BigInt(Date.now() + 7 * 86_400_000),
    });

    expect(await refreshAccessToken()).toBe("access-new");
    expect(request).toHaveBeenCalledWith(
      "iam-token-refresh",
      expect.any(Function),
    );

    vi.unstubAllGlobals();
  });
});
