"use client";

import { useCallback, useEffect, useState } from "react";

import { config } from "@/config";

// The refresh token lives in an HttpOnly cookie set by the server — it is never
// readable from JS. We keep only its expiry timestamp here (non-sensitive) so
// the route guard can tell whether a session is still alive without a network
// round-trip. The access token lives in memory only (see below).
export const SESSION_EXPIRES_KEY = "wms_session_expires";
export const USER_INFO_KEY = "wms_user_info";
export const ACCESS_TOKEN_KEY = "wms_access_token";
export const ACCESS_TOKEN_EXPIRES_KEY = "wms_access_token_expires";

const REFRESH_BUFFER_MS = 30_000;

const isBrowser = (): boolean => typeof window !== "undefined";

// ---- Access-token persistence (opt-in) ----
//
// By default the access token lives in memory only (see below). When
// NEXT_PUBLIC_PERSIST_ACCESS_TOKEN === "true" we additionally mirror it to
// localStorage so it survives a hard reload — handy for local dev/debugging.
// Read at call time (not module load) so tests can toggle it with vi.stubEnv.
const persistAccessToken = (): boolean => config.persistAccessToken;

// ---- Access token (in-memory only, unless persistence is enabled) ----
//
// Keeping the access token out of localStorage shrinks the XSS blast radius: a
// script injected into the page can't read it from storage. The cost is that a
// hard reload loses it — but the HttpOnly refresh cookie survives, so the
// authInterceptor silently mints a fresh access token on the first RPC.

let accessToken: string | null = null;
let accessTokenExpiresMs: number | null = null;

export function getToken(): string | null {
  return accessToken;
}

export function setToken(token: string): void {
  accessToken = token;
  if (persistAccessToken() && isBrowser()) {
    window.localStorage.setItem(ACCESS_TOKEN_KEY, token);
  }
}

/**
 * hydrateAccessToken restores the access token from localStorage into memory.
 * It is a no-op unless NEXT_PUBLIC_PERSIST_ACCESS_TOKEN is enabled. Called once
 * on module load so that after a page reload the token (and its expiry) is back
 * in memory before the first RPC, instead of relying on a refresh round-trip.
 */
export function hydrateAccessToken(): void {
  if (!persistAccessToken() || !isBrowser()) return;
  const storedToken = window.localStorage.getItem(ACCESS_TOKEN_KEY);
  if (!storedToken) return;
  accessToken = storedToken;
  const storedExpires = window.localStorage.getItem(ACCESS_TOKEN_EXPIRES_KEY);
  accessTokenExpiresMs = storedExpires ? Number(storedExpires) : null;
}

// ---- Token expiry (Unix ms from the server response) ----

export function setTokenExpires(expiresMs: bigint): void {
  accessTokenExpiresMs = Number(expiresMs);
  if (persistAccessToken() && isBrowser()) {
    window.localStorage.setItem(ACCESS_TOKEN_EXPIRES_KEY, expiresMs.toString());
  }
}

// ---- Session flag (mirrors the refresh cookie's expiry) ----

export function setSessionExpires(expiresMs: bigint): void {
  if (!isBrowser()) return;
  window.localStorage.setItem(SESSION_EXPIRES_KEY, expiresMs.toString());
}

/**
 * hasValidSession reports whether the refresh cookie is (most likely) still
 * alive, based on the expiry the server last told us. JS can't read the
 * HttpOnly cookie itself, so this timestamp is our proxy. The server remains
 * the source of truth — a refresh still fails cleanly if the cookie is gone.
 */
export function hasValidSession(): boolean {
  if (!isBrowser()) return false;
  const raw = window.localStorage.getItem(SESSION_EXPIRES_KEY);
  if (!raw) return false;
  return Number(raw) > Date.now();
}

// ---- Clear ----

export function clearToken(): void {
  accessToken = null;
  accessTokenExpiresMs = null;
  if (!isBrowser()) return;
  window.localStorage.removeItem(SESSION_EXPIRES_KEY);
  window.localStorage.removeItem(USER_INFO_KEY);
  window.localStorage.removeItem(ACCESS_TOKEN_KEY);
  window.localStorage.removeItem(ACCESS_TOKEN_EXPIRES_KEY);
}

// On a page reload this module is re-evaluated with empty in-memory state, so
// pull the persisted token (if any) back into memory before anything reads it.
hydrateAccessToken();

/**
 * isAuthenticated reports whether the session is still alive. The in-memory
 * access token is short-lived (minutes) and gone after a reload, so we also
 * accept a still-valid session flag: the authInterceptor will silently mint a
 * fresh access token from the refresh cookie on the next RPC. Checking only the
 * access token here would bounce the user to /login on every reload despite a
 * valid 7-day refresh cookie.
 */
export function isAuthenticated(): boolean {
  if (!isBrowser()) return false;
  if (
    accessToken &&
    (accessTokenExpiresMs === null || accessTokenExpiresMs > Date.now())
  ) {
    return true;
  }
  return hasValidSession();
}

export function isTokenExpiringSoon(): boolean {
  if (accessToken === null) return false;
  if (accessTokenExpiresMs === null) return false;
  return accessTokenExpiresMs - Date.now() < REFRESH_BUFFER_MS;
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
