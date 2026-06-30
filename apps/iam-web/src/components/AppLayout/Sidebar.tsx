"use client";

import {
  ApiOutlined,
  ApartmentOutlined,
  AppstoreOutlined,
  BranchesOutlined,
  DashboardOutlined,
  FlagOutlined,
  GlobalOutlined,
  LeftOutlined,
  LogoutOutlined,
  RightOutlined,
  SafetyCertificateOutlined,
  TeamOutlined,
  UserOutlined,
} from "@ant-design/icons";
import { AuthQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { Avatar, Button, Dropdown, Layout, Menu, Typography } from "antd";
import type { MenuProps } from "antd";
import { useLocale, useTranslations } from "next-intl";
import { useMemo, useState } from "react";

import { routes } from "@/config";
import { useAuth } from "@/lib/auth";
import { useCommon } from "@/lib/context";
import { Link, locales, usePathname, useRouter } from "@/navigation";
import { testIds } from "@/testIds";

import styles from "./styles.module.scss";

const { Sider } = Layout;

const localeLabels: Record<string, string> = {
  en: "English",
  vi: "Tiếng Việt",
};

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
  { key: "dashboard", href: routes.dashboard, labelKey: "Dashboard", icon: <DashboardOutlined /> },
  { key: "users", href: "/users", labelKey: "Users", icon: <TeamOutlined /> },
  { key: "organizations", href: "/organizations", labelKey: "Organizations", icon: <ApartmentOutlined /> },
  { key: "feature-flags", href: "/feature-flags", labelKey: "FeatureFlags", icon: <FlagOutlined /> },
  { key: "configs", href: "/configs", labelKey: "OrgConfigs", icon: <ApiOutlined /> },
  { key: "rules", href: "/rules", labelKey: "Rules", icon: <BranchesOutlined /> },
  {
    key: "master-data",
    labelKey: "MasterData",
    icon: <AppstoreOutlined />,
    children: [
      { key: "roles", href: "/roles", labelKey: "Roles", icon: <SafetyCertificateOutlined /> },
      { key: "apps", href: "/apps", labelKey: "Apps", icon: <AppstoreOutlined /> },
    ],
  },
];

export function Sidebar() {
  const t = useTranslations();
  const router = useRouter();
  const pathname = usePathname();
  const currentLocale = useLocale();
  const { logout } = useAuth();
  const { currentUser } = useCommon();
  const [collapsed, setCollapsed] = useState(false);

  // Logout is best-effort on the server: it clears the HttpOnly refresh cookie
  // and revokes the token. We clear local state and redirect regardless, so a
  // network failure never traps the user in the app.
  const logoutMutation = useMutation(AuthQuery.logout);

  const handleLogout = () => {
    logoutMutation.mutate({}, { onSettled: () => {
      logout();
      router.replace(routes.login);
    } });
  };

  const handleLocaleChange = (locale: string) => {
    router.replace(pathname, { locale });
  };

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
            label: t(`Nav.${item.labelKey}`),
            children: item.children.map((child) => ({
              key: child.key,
              icon: child.icon,
              label: <Link href={child.href}>{t(`Nav.${child.labelKey}`)}</Link>,
            })),
          };
        }
        return {
          key: item.key,
          icon: item.icon,
          label: <Link href={item.href}>{t(`Nav.${item.labelKey}`)}</Link>,
        };
      }),
    [t],
  );

  const profileMenuItems: MenuProps["items"] = [
    {
      key: "language",
      icon: <GlobalOutlined />,
      label: <span data-testid={testIds.localeSwitcher}>{t("Common.Language")}</span>,
      children: locales.map((locale) => ({
        key: locale,
        label: localeLabels[locale] ?? locale,
        disabled: locale === currentLocale,
        onClick: () => handleLocaleChange(locale),
      })),
    },
    { type: "divider" },
    {
      key: "logout",
      icon: <LogoutOutlined />,
      label: t("Common.Logout"),
      onClick: handleLogout,
    },
  ];

  const displayName = currentUser?.name || currentUser?.email || "";

  return (
    <Sider
      collapsible
      collapsed={collapsed}
      onCollapse={setCollapsed}
      width={240}
      theme="light"
      trigger={null}
      className={styles.sider}
      data-testid={testIds.appDrawer}
    >
      <div className={styles.logo}>
        {!collapsed && (
          <Typography.Title level={5} className={styles.logoTitle}>
            {t("App.name")}
          </Typography.Title>
        )}
        <Button
          type="text"
          size="small"
          className={styles.collapseBtn}
          icon={collapsed ? <RightOutlined /> : <LeftOutlined />}
          onClick={() => setCollapsed(!collapsed)}
        />
      </div>

      <div className={styles.menuWrapper}>
        <Menu
          mode="inline"
          theme="light"
          selectedKeys={[selectedKey]}
          defaultOpenKeys={defaultOpenKeys}
          items={items}
          data-testid={testIds.appDrawerMenu}
        />
      </div>

      <Dropdown menu={{ items: profileMenuItems }} trigger={["click"]} placement="topRight">
        <div className={styles.profile} data-testid={testIds.appDrawerProfile}>
          <Avatar size="small" icon={<UserOutlined />} />
          {!collapsed && displayName ? <span className={styles.profileName}>{displayName}</span> : null}
        </div>
      </Dropdown>
    </Sider>
  );
}
