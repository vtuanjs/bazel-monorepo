"use client";

import { fromJsonString, toJsonString } from "@bufbuild/protobuf";
import type { DescMessage, MessageShape } from "@bufbuild/protobuf";
// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

export interface Breadcrumb {
  title: ReactNode;
  href?: string;
}

// The shared app-shell UI state: the current user (persisted to localStorage so
// the UI re-hydrates on reload without another round-trip) plus the breadcrumbs
// and selected menu that drive the sidebar highlight + breadcrumb trail. The
// user message type differs per app, so the context is created by a factory the
// app calls with its own proto schema + storage key.
export interface CommonContextValue<TUser> {
  currentUser: TUser | null;
  setCurrentUser: (user: TUser | null) => void;
  breadcrumbs: Breadcrumb[];
  setBreadcrumbs: (items: Breadcrumb[]) => void;
  selectedMenu: string;
  setSelectedMenu: (key: string) => void;
}

export interface BreadcrumbItem {
  title: string;
  href?: string;
}

/**
 * createCommonContext builds the app-shell context bound to a concrete user
 * message type. The app instantiates it once with its `userInfoKey` (localStorage
 * key, e.g. `"wms_user_info"`) and the proto schema used to (de)serialize the
 * stored user. It returns the provider, the `useCommon` accessor, and a
 * `usePageMeta(menuKey, breadcrumbs)` hook that sets the selected menu +
 * breadcrumbs for a page (replacing the per-page effect).
 */
export function createCommonContext<Desc extends DescMessage>(opts: {
  userInfoKey: string;
  schema: Desc;
}) {
  type TUser = MessageShape<Desc>;
  const { userInfoKey, schema } = opts;

  const CommonContext = createContext<CommonContextValue<TUser> | null>(null);

  function loadCurrentUser(): TUser | null {
    if (typeof window === "undefined") return null;
    const raw = window.localStorage.getItem(userInfoKey);
    if (!raw) return null;
    try {
      return fromJsonString(schema, raw);
    } catch {
      window.localStorage.removeItem(userInfoKey);
      return null;
    }
  }

  function CommonProvider({ children }: { children: ReactNode }) {
    const [currentUser, setCurrentUserState] = useState<TUser | null>(null);
    const [breadcrumbs, setBreadcrumbs] = useState<Breadcrumb[]>([]);
    const [selectedMenu, setSelectedMenu] = useState<string>("");

    useEffect(() => {
      setCurrentUserState(loadCurrentUser());
    }, []);

    const setCurrentUser = useCallback((user: TUser | null) => {
      setCurrentUserState(user);
      if (typeof window === "undefined") return;
      if (user) {
        window.localStorage.setItem(userInfoKey, toJsonString(schema, user));
      } else {
        window.localStorage.removeItem(userInfoKey);
      }
    }, []);

    const value = useMemo<CommonContextValue<TUser>>(
      () => ({
        currentUser,
        setCurrentUser,
        breadcrumbs,
        setBreadcrumbs,
        selectedMenu,
        setSelectedMenu,
      }),
      [currentUser, setCurrentUser, breadcrumbs, selectedMenu],
    );

    return (
      <CommonContext.Provider value={value}>{children}</CommonContext.Provider>
    );
  }

  /**
   * useCommon returns the shared UI context (current user, breadcrumbs, selected
   * menu). Throws when used outside of <CommonProvider>.
   */
  function useCommon(): CommonContextValue<TUser> {
    const ctx = useContext(CommonContext);
    if (!ctx) {
      throw new Error("useCommon must be used within a CommonProvider");
    }
    return ctx;
  }

  /**
   * usePageMeta sets the selected menu + breadcrumbs for the current page,
   * replacing the per-page `setSelectedMenu`/`setBreadcrumbs` effect.
   */
  function usePageMeta(menuKey: string, breadcrumbs: BreadcrumbItem[]) {
    const { setSelectedMenu, setBreadcrumbs } = useCommon();
    const breadcrumbKey = breadcrumbs.map((b) => b.title).join("|");

    useEffect(() => {
      setSelectedMenu(menuKey);
      setBreadcrumbs(breadcrumbs);
      // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [menuKey, breadcrumbKey, setSelectedMenu, setBreadcrumbs]);
  }

  return { CommonProvider, useCommon, usePageMeta };
}
