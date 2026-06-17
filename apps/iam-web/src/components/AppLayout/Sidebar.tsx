"use client";

import {
  ApiOutlined,
  ApartmentOutlined,
  AppstoreOutlined,
  DashboardOutlined,
  FlagOutlined,
  SafetyCertificateOutlined,
  TeamOutlined,
} from "@ant-design/icons";
import { Layout, Menu } from "antd";
import { useTranslations } from "next-intl";
import { useMemo } from "react";

import { Link, usePathname } from "@/navigation";

const { Sider } = Layout;

interface NavLeaf {
  key: string;
  href: string;
  labelKey: keyof IntlMessages["Nav"];
  icon: React.ReactNode;
}

interface NavGroup {
  key: string;
  labelKey: keyof IntlMessages["Nav"];
  icon: React.ReactNode;
  children: NavLeaf[];
}

type NavItem = NavLeaf | NavGroup;

function isNavGroup(item: NavItem): item is NavGroup {
  return "children" in item;
}

const NAV_ITEMS: NavItem[] = [
  { key: "dashboard", href: "/dashboard", labelKey: "Dashboard", icon: <DashboardOutlined /> },
  { key: "users", href: "/users", labelKey: "Users", icon: <TeamOutlined /> },
  { key: "organizations", href: "/organizations", labelKey: "Organizations", icon: <ApartmentOutlined /> },
  { key: "feature-flags", href: "/feature-flags", labelKey: "FeatureFlags", icon: <FlagOutlined /> },
  { key: "org-configs", href: "/org-configs", labelKey: "OrgConfigs", icon: <ApiOutlined /> },
  {
    key: "master-data",
    labelKey: "MasterData",
    icon: <AppstoreOutlined />,
    children: [
      { key: "roles", href: "/roles", labelKey: "Roles", icon: <SafetyCertificateOutlined /> },
    ],
  },
];

export function Sidebar() {
  const t = useTranslations("Nav");
  const pathname = usePathname();

  const selectedKey = useMemo(() => {
    for (const item of NAV_ITEMS) {
      if (isNavGroup(item)) {
        const child = item.children.find((c) => pathname.startsWith(c.href));
        if (child) return child.key;
      } else if (pathname.startsWith(item.href)) {
        return item.key;
      }
    }
    return "dashboard";
  }, [pathname]);

  const defaultOpenKeys = useMemo(() => {
    for (const item of NAV_ITEMS) {
      if (isNavGroup(item) && item.children.some((c) => pathname.startsWith(c.href))) {
        return [item.key];
      }
    }
    return [];
  }, [pathname]);

  const items = useMemo(
    () =>
      NAV_ITEMS.map((item) => {
        if (isNavGroup(item)) {
          return {
            key: item.key,
            icon: item.icon,
            label: t(item.labelKey),
            children: item.children.map((child) => ({
              key: child.key,
              icon: child.icon,
              label: <Link href={child.href}>{t(child.labelKey)}</Link>,
            })),
          };
        }
        return {
          key: item.key,
          icon: item.icon,
          label: <Link href={item.href}>{t(item.labelKey)}</Link>,
        };
      }),
    [t],
  );

  return (
    <Sider breakpoint="lg" collapsedWidth="0" width={240} theme="light" style={{ overflowY: "auto" }}>
      <Menu
        mode="inline"
        theme="light"
        selectedKeys={[selectedKey]}
        defaultOpenKeys={defaultOpenKeys}
        items={items}
      />
    </Sider>
  );
}
