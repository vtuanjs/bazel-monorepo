"use client";

import { Spin } from "antd";
import { useEffect, useState, type ReactNode } from "react";

import { AppLayout } from "@/components/AppLayout";
import { isAuthenticated } from "@/lib/auth";
import { usePathname, useRouter } from "@/navigation";

export default function PrivateLayout({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!isAuthenticated()) {
      const callbackUrl = encodeURIComponent(pathname);
      router.replace(`/login?callbackUrl=${callbackUrl}`);
      return;
    }
    setReady(true);
  }, [pathname, router]);

  if (!ready) {
    return (
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          height: "100vh",
        }}
      >
        <Spin size="large" />
      </div>
    );
  }

  return <AppLayout>{children}</AppLayout>;
}
