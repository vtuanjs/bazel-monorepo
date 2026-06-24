"use client";

import { fromJsonString, toJsonString } from "@bufbuild/protobuf";
import type { GetCurrentUserResponse } from "@vtuanjsorg/api-client";
import { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import { USER_INFO_KEY } from "@/lib/auth";

// The current user is the GetCurrentUser response: the user profile, the
// selected org, and the user's roles in that org. It's persisted to
// localStorage after ExchangeToken so the UI re-hydrates on reload without
// another round-trip.
export interface CommonContextValue {
  currentUser: GetCurrentUserResponse | null;
  setCurrentUser: (user: GetCurrentUserResponse | null) => void;
}

const CommonContext = createContext<CommonContextValue | null>(null);

function loadCurrentUser(): GetCurrentUserResponse | null {
  if (typeof window === "undefined") return null;
  const raw = window.localStorage.getItem(USER_INFO_KEY);
  if (!raw) return null;
  try {
    return fromJsonString(GetCurrentUserResponseSchema, raw);
  } catch {
    window.localStorage.removeItem(USER_INFO_KEY);
    return null;
  }
}

export function CommonProvider({ children }: { children: ReactNode }) {
  const [currentUser, setCurrentUserState] =
    useState<GetCurrentUserResponse | null>(null);

  useEffect(() => {
    setCurrentUserState(loadCurrentUser());
  }, []);

  const setCurrentUser = useCallback(
    (user: GetCurrentUserResponse | null) => {
      setCurrentUserState(user);
      if (typeof window === "undefined") return;
      if (user) {
        window.localStorage.setItem(
          USER_INFO_KEY,
          toJsonString(GetCurrentUserResponseSchema, user),
        );
      } else {
        window.localStorage.removeItem(USER_INFO_KEY);
      }
    },
    [],
  );

  const value = useMemo<CommonContextValue>(
    () => ({ currentUser, setCurrentUser }),
    [currentUser, setCurrentUser],
  );

  return (
    <CommonContext.Provider value={value}>{children}</CommonContext.Provider>
  );
}

/**
 * useCommon returns the shared UI context (the current user + org). Throws when
 * used outside of <CommonProvider>.
 */
export function useCommon(): CommonContextValue {
  const ctx = useContext(CommonContext);
  if (!ctx) {
    throw new Error("useCommon must be used within a CommonProvider");
  }
  return ctx;
}
