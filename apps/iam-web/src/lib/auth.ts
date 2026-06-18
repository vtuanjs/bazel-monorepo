"use client";

import { useCallback, useEffect, useState } from "react";

export const TOKEN_KEY = "iam_token";
export const REFRESH_KEY = "iam_refresh_token";
export const TOKEN_EXPIRES_KEY = "iam_token_expires";
export const REFRESH_EXPIRES_KEY = "iam_refresh_token_expires";
export const USER_INFO_KEY = "iam_user_info";

const REFRESH_BUFFER_MS = 30_000;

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

// ---- Token expiry (Unix ms from the server response) ----

export function setTokenExpires(expiresMs: bigint): void {
  if (!isBrowser()) return;
  window.localStorage.setItem(TOKEN_EXPIRES_KEY, expiresMs.toString());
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

export function setRefreshTokenExpires(expiresMs: bigint): void {
  if (!isBrowser()) return;
  window.localStorage.setItem(REFRESH_EXPIRES_KEY, expiresMs.toString());
}

// ---- Clear ----

export function clearToken(): void {
  if (!isBrowser()) return;
  window.localStorage.removeItem(TOKEN_KEY);
  window.localStorage.removeItem(REFRESH_KEY);
  window.localStorage.removeItem(TOKEN_EXPIRES_KEY);
  window.localStorage.removeItem(REFRESH_EXPIRES_KEY);
  window.localStorage.removeItem(USER_INFO_KEY);
}

// An absent expiry is treated as "valid" so legacy sessions (stored before the
// expiry was persisted) keep working until their tokens are actually rejected.
function isUnexpired(rawMs: string | null): boolean {
  if (!rawMs) return true;
  return Number(rawMs) > Date.now();
}

/**
 * isAuthenticated reports whether the session is still alive. The access token
 * is short-lived (minutes), so we also accept a still-valid refresh token: the
 * authInterceptor will silently mint a fresh access token on the next RPC.
 * Checking only the access token here would bounce the user to /login every
 * time they idle past the access TTL, despite a valid 7-day refresh token.
 */
export function isAuthenticated(): boolean {
  if (!isBrowser()) return false;
  if (getToken() && isUnexpired(window.localStorage.getItem(TOKEN_EXPIRES_KEY))) {
    return true;
  }
  return (
    !!getRefreshToken() &&
    isUnexpired(window.localStorage.getItem(REFRESH_EXPIRES_KEY))
  );
}

export function isTokenExpiringSoon(): boolean {
  if (!isBrowser()) return false;
  if (!getToken()) return false;
  const raw = window.localStorage.getItem(TOKEN_EXPIRES_KEY);
  if (!raw) return false;
  return Number(raw) - Date.now() < REFRESH_BUFFER_MS;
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
