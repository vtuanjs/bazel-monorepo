"use client";

import { LogoutOutlined, UserOutlined } from "@ant-design/icons";
import { Avatar, Dropdown, Layout, Space, Typography } from "antd";
import type { MenuProps } from "antd";
import { useTranslations } from "next-intl";

import { useAuth } from "@/lib/auth";
import { useCommon } from "@/lib/context";
import { useRouter } from "@/navigation";

import styles from "./styles.module.scss";

const { Header: AntHeader } = Layout;

export function Header() {
  const t = useTranslations();
  const router = useRouter();
  const { logout } = useAuth();
  const { userInfo } = useCommon();

  const handleLogout = () => {
    logout();
    router.replace("/login");
  };

  const menuItems: MenuProps["items"] = [
    {
      key: "logout",
      icon: <LogoutOutlined />,
      label: t("Common.Logout"),
      onClick: handleLogout,
    },
  ];

  const displayName = userInfo?.name || userInfo?.email || "";

  return (
    <AntHeader className={styles.header}>
      <Typography.Title level={4} className={styles.title}>
        {t("App.name")}
      </Typography.Title>
      <Dropdown menu={{ items: menuItems }} trigger={["click"]}>
        <Space className={styles.userTrigger}>
          <Avatar icon={<UserOutlined />} />
          {displayName ? <span>{displayName}</span> : null}
        </Space>
      </Dropdown>
    </AntHeader>
  );
}
