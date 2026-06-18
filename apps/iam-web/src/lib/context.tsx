"use client";

import { fromJsonString, toJsonString } from "@bufbuild/protobuf";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { UserMessageSchema } from "@vtuanjsorg/api-client";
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

export interface Breadcrumb {
  title: ReactNode;
  href?: string;
}

export interface CommonContextValue {
  breadcrumbs: Breadcrumb[];
  setBreadcrumbs: (items: Breadcrumb[]) => void;
  selectedMenu: string;
  setSelectedMenu: (key: string) => void;
  userInfo: UserMessage | null;
  setUserInfo: (user: UserMessage | null) => void;
}

const CommonContext = createContext<CommonContextValue | null>(null);

function loadUserInfo(): UserMessage | null {
  if (typeof window === "undefined") return null;
  const raw = window.localStorage.getItem(USER_INFO_KEY);
  if (!raw) return null;
  try {
    return fromJsonString(UserMessageSchema, raw);
  } catch {
    window.localStorage.removeItem(USER_INFO_KEY);
    return null;
  }
}

export function CommonProvider({ children }: { children: ReactNode }) {
  const [breadcrumbs, setBreadcrumbs] = useState<Breadcrumb[]>([]);
  const [selectedMenu, setSelectedMenu] = useState<string>("");
  const [userInfo, setUserInfoState] = useState<UserMessage | null>(null);

  useEffect(() => {
    setUserInfoState(loadUserInfo());
  }, []);

  const setUserInfo = useCallback((user: UserMessage | null) => {
    setUserInfoState(user);
    if (typeof window === "undefined") return;
    if (user) {
      window.localStorage.setItem(
        USER_INFO_KEY,
        toJsonString(UserMessageSchema, user),
      );
    } else {
      window.localStorage.removeItem(USER_INFO_KEY);
    }
  }, []);

  const value = useMemo<CommonContextValue>(
    () => ({
      breadcrumbs,
      setBreadcrumbs,
      selectedMenu,
      setSelectedMenu,
      userInfo,
      setUserInfo,
    }),
    [breadcrumbs, selectedMenu, userInfo],
  );

  return (
    <CommonContext.Provider value={value}>{children}</CommonContext.Provider>
  );
}

/**
 * useCommon returns the shared UI context (breadcrumbs, selected menu, current
 * user). Throws when used outside of <CommonProvider>.
 */
export function useCommon(): CommonContextValue {
  const ctx = useContext(CommonContext);
  if (!ctx) {
    throw new Error("useCommon must be used within a CommonProvider");
  }
  return ctx;
}
