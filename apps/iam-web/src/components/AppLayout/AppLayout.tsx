"use client";

import { Layout } from "antd";
import type { ReactNode } from "react";

import { Header } from "./Header";
import { Sidebar } from "./Sidebar";
import styles from "./styles.module.scss";

const { Content } = Layout;

export function AppLayout({ children }: { children: ReactNode }) {
  return (
    <Layout className={styles.layout}>
      <Header />
      <Layout className={styles.innerLayout}>
        <Sidebar />
        <Content className={styles.content}>{children}</Content>
      </Layout>
    </Layout>
  );
}
