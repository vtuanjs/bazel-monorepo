"use client";

import "@ant-design/v5-patch-for-react-19";

import { AntdRegistry } from "@ant-design/nextjs-registry";
import { TransportProvider } from "@connectrpc/connect-query";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { App as AntdApp, ConfigProvider } from "antd";
import { useState, type ReactNode } from "react";

import { CommonProvider } from "@/lib/context";
import { makeTransport } from "@/lib/transport";
import { themeConfig } from "@/theme/themeConfig";

export function Providers({ children }: { children: ReactNode }) {
  // One transport + one QueryClient per browser session.
  const [transport] = useState(() => makeTransport());
  const [queryClient] = useState(() => new QueryClient());

  return (
    <AntdRegistry>
      <ConfigProvider theme={themeConfig}>
        <AntdApp>
          <TransportProvider transport={transport}>
            <QueryClientProvider client={queryClient}>
              <CommonProvider>{children}</CommonProvider>
            </QueryClientProvider>
          </TransportProvider>
        </AntdApp>
      </ConfigProvider>
    </AntdRegistry>
  );
}
