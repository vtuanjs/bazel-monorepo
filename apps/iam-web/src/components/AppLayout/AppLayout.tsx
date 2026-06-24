"use client";

import { HomeOutlined } from "@ant-design/icons";
import { Breadcrumb, Layout } from "antd";
import type { ReactNode } from "react";

import { routes } from "@/config";
import { useCommon } from "@/lib/context";
import { Link } from "@/navigation";

import { Sidebar } from "./Sidebar";
import styles from "./styles.module.scss";

const { Content } = Layout;

export function AppLayout({ children }: { children: ReactNode }) {
  const { breadcrumbs } = useCommon();

  const breadcrumbItems = [
    {
      title: (
        <Link href={routes.dashboard}>
          <HomeOutlined />
        </Link>
      ),
    },
    ...breadcrumbs.map((item, index) => {
      const isLast = index === breadcrumbs.length - 1;
      return {
        title:
          item.href && !isLast ? (
            <Link href={item.href}>{item.title}</Link>
          ) : (
            item.title
          ),
      };
    }),
  ];

  return (
    <Layout className={styles.layout} data-testid="app-layout">
      <Sidebar />
      <Content className={styles.content} data-testid="app-content">
        {breadcrumbs.length > 0 && (
          <Breadcrumb
            className={styles.breadcrumb}
            items={breadcrumbItems}
          />
        )}
        {children}
      </Content>
    </Layout>
  );
}
