"use client";

import { LogoutOutlined } from "@ant-design/icons";
import { Button, Layout, Space, Typography } from "antd";
import { useTranslations } from "next-intl";
import type { ReactNode } from "react";

import { useAuth } from "@/lib/auth";
import { broadcastLogout } from "@/lib/auth-channel";
import { useCommon } from "@/lib/context";
import { redirectToIamLogin } from "@/lib/sso";

const { Header, Content } = Layout;
const { Text } = Typography;

export function AppLayout({ children }: { children: ReactNode }) {
  const t = useTranslations("Wms");
  const { currentUser } = useCommon();
  const { logout } = useAuth();

  // Logout is local-only (clear tokens) + tell other tabs, then bounce to
  // iam-web. There is no wms session on the server to tear down.
  const onLogout = () => {
    logout();
    broadcastLogout();
    redirectToIamLogin();
  };

  return (
    <Layout style={{ minHeight: "100vh" }} data-testid="app-layout">
      <Header
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
        }}
      >
        <Text strong style={{ color: "#fff", fontSize: 18 }}>
          {t("AppName")}
        </Text>
        <Space size="middle">
          {currentUser?.org && (
            <Text style={{ color: "#fff" }} data-testid="app-current-org">
              {currentUser.org.name}
            </Text>
          )}
          {currentUser?.user && (
            <Text style={{ color: "rgba(255,255,255,0.85)" }}>
              {currentUser.user.name || currentUser.user.email}
            </Text>
          )}
          <Button
            icon={<LogoutOutlined />}
            onClick={onLogout}
            data-testid="logout-button"
          >
            {t("Logout")}
          </Button>
        </Space>
      </Header>
      <Content data-testid="app-content">{children}</Content>
    </Layout>
  );
}
