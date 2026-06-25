"use client";

import {
  AppstoreOutlined,
  DashboardOutlined,
  DownloadOutlined,
  GlobalOutlined,
  InboxOutlined,
  LeftOutlined,
  LogoutOutlined,
  RightOutlined,
  SwapOutlined,
  UploadOutlined,
  UserOutlined,
} from "@ant-design/icons";
import { Avatar, Button, Dropdown, Layout, Menu, Typography } from "antd";
import type { MenuProps } from "antd";
import { useLocale, useTranslations } from "next-intl";
import { useMemo, useState } from "react";

import { routes } from "@/config";
import { useAuth } from "@/lib/auth";
import { broadcastLogout } from "@/lib/auth-channel";
import { useCommon } from "@/lib/context";
import { redirectToIamLogin } from "@/lib/sso";
import { Link, locales, usePathname, useRouter } from "@/navigation";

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
  icon?: React.ReactNode;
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
  {
    key: "master-data",
    labelKey: "MasterData",
    icon: <AppstoreOutlined />,
    children: [
      { key: "items", href: routes.items, labelKey: "Items" },
      { key: "item-groups", href: routes.itemGroups, labelKey: "ItemGroups" },
      { key: "partners", href: routes.partners, labelKey: "Partners" },
      { key: "zones", href: routes.zones, labelKey: "Zones" },
      { key: "locations", href: routes.locations, labelKey: "Locations" },
      { key: "unit-loads", href: routes.unitLoads, labelKey: "UnitLoads" },
    ],
  },
  {
    key: "inbound",
    labelKey: "Inbound",
    icon: <DownloadOutlined />,
    children: [
      { key: "inbound-orders", href: routes.inboundOrders, labelKey: "InboundOrders" },
      { key: "receipt-notes", href: routes.receiptNotes, labelKey: "ReceiptNotes" },
      { key: "put-away", href: routes.putAway, labelKey: "PutAway" },
    ],
  },
  {
    key: "outbound",
    labelKey: "Outbound",
    icon: <UploadOutlined />,
    children: [
      { key: "outbound-orders", href: routes.outboundOrders, labelKey: "OutboundOrders" },
      { key: "picklist", href: routes.picklist, labelKey: "Picklist" },
      { key: "packing", href: routes.packing, labelKey: "Packing" },
      { key: "delivery-notes", href: routes.deliveryNotes, labelKey: "DeliveryNotes" },
    ],
  },
  {
    key: "stock-control",
    labelKey: "StockControl",
    icon: <SwapOutlined />,
    children: [
      { key: "inventory", href: routes.inventory, labelKey: "Inventory" },
      { key: "stock-adjustments", href: routes.stockAdjustments, labelKey: "StockAdjustments" },
      { key: "stock-transfers", href: routes.stockTransfers, labelKey: "StockTransfers" },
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

  // wms-web has no server session to tear down: clear local tokens, tell other
  // tabs, then bounce to the iam-web login page (the SSO identity provider).
  const handleLogout = () => {
    logout();
    broadcastLogout();
    redirectToIamLogin();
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
      label: t("Common.Language"),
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

  const user = currentUser?.user;
  const displayName = user?.name || user?.email || "";

  return (
    <Sider
      collapsible
      collapsed={collapsed}
      onCollapse={setCollapsed}
      width={240}
      theme="light"
      trigger={null}
      className={styles.sider}
      data-testid="app-sidebar"
    >
      <div className={styles.logo}>
        {!collapsed && (
          <Typography.Title level={5} className={styles.logoTitle}>
            <InboxOutlined /> {t("App.name")}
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
          data-testid="sidebar-menu"
        />
      </div>

      <Dropdown menu={{ items: profileMenuItems }} trigger={["click"]} placement="topRight">
        <div className={styles.profile} data-testid="sidebar-profile">
          <Avatar size="small" icon={<UserOutlined />} />
          {!collapsed && displayName ? <span className={styles.profileName}>{displayName}</span> : null}
        </div>
      </Dropdown>
    </Sider>
  );
}
