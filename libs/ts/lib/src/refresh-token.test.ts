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
  clearToken,
  getToken,
  hasValidSession,
  setSessionExpires,
  setToken,
  setTokenExpires,
} from "./auth";
import { refreshAccessToken } from "./refresh-token";

const futureSession = () => setSessionExpires(BigInt(Date.now() + 7 * 86_400_000));

describe("refreshAccessToken", () => {
  beforeEach(() => {
    clearToken();
    generateToken.mockReset();
  });
  afterEach(() => {
    clearToken();
  });

  it("returns null without calling the server when there is no live session", async () => {
    expect(await refreshAccessToken()).toBeNull();
    expect(generateToken).not.toHaveBeenCalled();
  });

  it("mints a fresh access token from the cookie session on success", async () => {
    futureSession();
    generateToken.mockResolvedValueOnce({
      accessToken: "access-new",
      accessTokenExpiresAt: BigInt(Date.now() + 900_000),
      // The rotated refresh token is returned via Set-Cookie, not the body.
      refreshToken: "",
      refreshTokenExpiresAt: BigInt(Date.now() + 7 * 86_400_000),
    });

    expect(await refreshAccessToken()).toBe("access-new");
    expect(getToken()).toBe("access-new");
    // No refresh token is sent in the request body — it rides in the cookie.
    expect(generateToken).toHaveBeenCalledWith({});
    expect(hasValidSession()).toBe(true);
  });

  it("clears the session on a genuine auth rejection", async () => {
    futureSession();
    setToken("access-old");
    setTokenExpires(BigInt(Date.now() + 15_000));
    generateToken.mockRejectedValueOnce(
      new ConnectError("invalid refresh token", Code.Unauthenticated),
    );

    expect(await refreshAccessToken()).toBeNull();
    expect(getToken()).toBeNull();
    expect(hasValidSession()).toBe(false);
  });

  it("skips the network call when the in-memory token is already fresh", async () => {
    setToken("access-fresh");
    setTokenExpires(BigInt(Date.now() + 900_000));
    futureSession();

    expect(await refreshAccessToken()).toBe("access-fresh");
    expect(generateToken).not.toHaveBeenCalled();
  });

  it("keeps the session and rethrows on a transient failure", async () => {
    futureSession();
    setToken("access-old");
    setTokenExpires(BigInt(Date.now() + 15_000));
    generateToken.mockRejectedValueOnce(
      new ConnectError("upstream down", Code.Unavailable),
    );

    await expect(refreshAccessToken()).rejects.toThrow();
    // Session survives so a later attempt can recover.
    expect(getToken()).toBe("access-old");
    expect(hasValidSession()).toBe(true);
  });

  it("serializes the refresh through a Web Lock when available", async () => {
    const request = vi.fn(
      (_name: string, fn: () => Promise<unknown>) => fn(),
    );
    vi.stubGlobal("navigator", { locks: { request } });

    futureSession();
    generateToken.mockResolvedValueOnce({
      accessToken: "access-new",
      accessTokenExpiresAt: BigInt(Date.now() + 900_000),
      refreshToken: "",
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
