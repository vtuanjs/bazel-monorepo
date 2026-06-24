"use client";

import { Loader } from "@vtuanjsorg/ui";
import { useEffect, useState, type ReactNode } from "react";

import { queryParams, routes } from "@/config";
import { AppLayout } from "@/components/AppLayout";
import { isAuthenticated } from "@/lib/auth";
import { onAuthLogout } from "@/lib/auth-channel";
import { usePathname, useRouter } from "@/navigation";

export default function PrivateLayout({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!isAuthenticated()) {
      const cb = encodeURIComponent(pathname);
      router.replace(`${routes.login}?${queryParams.callbackUrl}=${cb}`);
      return;
    }
    setReady(true);
  }, [pathname, router]);

  // When another tab ends the session, redirect this one too.
  useEffect(
    () => onAuthLogout(() => router.replace(`${routes.login}?${queryParams.reason}=session-expired`)),
    [router],
  );

  if (!ready) {
    return <Loader fullHeight />;
  }

  return <AppLayout>{children}</AppLayout>;
}
