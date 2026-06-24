"use client";

import { Layout } from "antd";
import type { ReactNode } from "react";

const { Content } = Layout;

export default function PublicLayout({ children }: { children: ReactNode }) {
  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Content
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          padding: 24,
        }}
      >
        <div style={{ width: "100%", maxWidth: 420 }} data-testid="public-layout">{children}</div>
      </Content>
    </Layout>
  );
}
