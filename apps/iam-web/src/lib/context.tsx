"use client";

import type { UserMessage } from "@vtuanjsorg/api-client";
import {
  createContext,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";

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

export function CommonProvider({ children }: { children: ReactNode }) {
  const [breadcrumbs, setBreadcrumbs] = useState<Breadcrumb[]>([]);
  const [selectedMenu, setSelectedMenu] = useState<string>("");
  const [userInfo, setUserInfo] = useState<UserMessage | null>(null);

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
