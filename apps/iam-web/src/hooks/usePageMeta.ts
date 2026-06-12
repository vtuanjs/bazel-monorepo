"use client";

import { useEffect } from "react";

import { useCommon } from "@/lib/context";

export interface BreadcrumbItem {
  title: string;
  href?: string;
}

export function usePageMeta(menuKey: string, breadcrumbs: BreadcrumbItem[]) {
  const { setSelectedMenu, setBreadcrumbs } = useCommon();
  const breadcrumbKey = breadcrumbs.map((b) => b.title).join("|");

  useEffect(() => {
    setSelectedMenu(menuKey);
    setBreadcrumbs(breadcrumbs);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [menuKey, breadcrumbKey, setSelectedMenu, setBreadcrumbs]);
}
