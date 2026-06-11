"use client";

import { useCallback, useEffect, useState } from "react";

export const TOKEN_KEY = "iam_token";
export const REFRESH_KEY = "iam_refresh_token";

const isBrowser = (): boolean => typeof window !== "undefined";

// ---- Access token ----

export function getToken(): string | null {
  if (!isBrowser()) return null;
  return window.localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string): void {
  if (!isBrowser()) return;
  window.localStorage.setItem(TOKEN_KEY, token);
}

// ---- Refresh token ----

export function getRefreshToken(): string | null {
  if (!isBrowser()) return null;
  return window.localStorage.getItem(REFRESH_KEY);
}

export function setRefreshToken(token: string): void {
  if (!isBrowser()) return;
  window.localStorage.setItem(REFRESH_KEY, token);
}

// ---- Clear ----

export function clearToken(): void {
  if (!isBrowser()) return;
  window.localStorage.removeItem(TOKEN_KEY);
  window.localStorage.removeItem(REFRESH_KEY);
}

/**
 * decodeJwtExp reads the `exp` (seconds since epoch) claim from a JWT payload.
 * Returns null when the token is missing, malformed, or has no exp.
 */
function decodeJwtExp(token: string): number | null {
  const parts = token.split(".");
  if (parts.length < 2) return null;
  const payload = parts[1];
  if (!payload) return null;
  try {
    // Convert base64url -> base64 before decoding.
    const base64 = payload.replace(/-/g, "+").replace(/_/g, "/");
    const json = isBrowser()
      ? window.atob(base64)
      : Buffer.from(base64, "base64").toString("binary");
    const claims = JSON.parse(json) as { exp?: number };
    return typeof claims.exp === "number" ? claims.exp : null;
  } catch {
    return null;
  }
}

/**
 * isAuthenticated returns true when a token is present and (if it carries an
 * exp claim) not expired. Tokens without an exp claim are treated as valid.
 */
export function isAuthenticated(): boolean {
  const token = getToken();
  if (!token) return false;
  const exp = decodeJwtExp(token);
  if (exp === null) return true;
  return exp * 1000 > Date.now();
}

export interface UseAuth {
  token: string | null;
  isAuthenticated: boolean;
  logout: () => void;
}

/**
 * useAuth exposes the current token, whether the session is valid, and a
 * logout helper that clears stored tokens. State is read on mount so it stays
 * SSR-safe (server renders see no token).
 */
export function useAuth(): UseAuth {
  const [token, setTokenState] = useState<string | null>(null);
  const [authed, setAuthed] = useState(false);

  useEffect(() => {
    setTokenState(getToken());
    setAuthed(isAuthenticated());
  }, []);

  const logout = useCallback(() => {
    clearToken();
    setTokenState(null);
    setAuthed(false);
  }, []);

  return { token, isAuthenticated: authed, logout };
}
