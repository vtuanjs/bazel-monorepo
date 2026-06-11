"use client";

import {
  ApiOutlined,
  ApartmentOutlined,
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

interface NavItem {
  key: string;
  href: string;
  labelKey: keyof IntlMessages["Nav"];
  icon: React.ReactNode;
}

const NAV_ITEMS: NavItem[] = [
  { key: "dashboard", href: "/dashboard", labelKey: "Dashboard", icon: <DashboardOutlined /> },
  { key: "users", href: "/users", labelKey: "Users", icon: <TeamOutlined /> },
  { key: "organizations", href: "/organizations", labelKey: "Organizations", icon: <ApartmentOutlined /> },
  { key: "roles", href: "/roles", labelKey: "Roles", icon: <SafetyCertificateOutlined /> },
  { key: "feature-flags", href: "/feature-flags", labelKey: "FeatureFlags", icon: <FlagOutlined /> },
  { key: "org-configs", href: "/org-configs", labelKey: "OrgConfigs", icon: <ApiOutlined /> },
];

export function Sidebar() {
  const t = useTranslations("Nav");
  const pathname = usePathname();

  const selectedKey = useMemo(() => {
    const match = NAV_ITEMS.find((item) => pathname.startsWith(item.href));
    return match?.key ?? "dashboard";
  }, [pathname]);

  const items = useMemo(
    () =>
      NAV_ITEMS.map((item) => ({
        key: item.key,
        icon: item.icon,
        label: <Link href={item.href}>{t(item.labelKey)}</Link>,
      })),
    [t],
  );

  return (
    <Sider breakpoint="lg" collapsedWidth="0" width={240} theme="light">
      <Menu mode="inline" theme="light" selectedKeys={[selectedKey]} items={items} />
    </Sider>
  );
}
