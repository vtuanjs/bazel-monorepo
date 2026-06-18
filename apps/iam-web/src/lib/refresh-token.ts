"use client";

import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { AuthService } from "@vtuanjsorg/api-client";

import {
  clearToken,
  getRefreshToken,
  setRefreshToken,
  setToken,
  setTokenExpires,
} from "./auth";

let refreshPromise: Promise<string | null> | null = null;

export async function refreshAccessToken(): Promise<string | null> {
  if (refreshPromise) return refreshPromise;

  const refresh = getRefreshToken();
  if (!refresh) return null;

  refreshPromise = (async () => {
    try {
      const transport = createConnectTransport({
        baseUrl: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8083",
      });
      const client = createClient(AuthService, transport);
      const res = await client.generateToken({ refreshToken: refresh });
      setToken(res.accessToken);
      setTokenExpires(res.accessTokenExpiresAt);
      if (res.refreshToken) {
        setRefreshToken(res.refreshToken);
      }
      return res.accessToken;
    } catch {
      clearToken();
      return null;
    } finally {
      refreshPromise = null;
    }
  })();

  return refreshPromise;
}
