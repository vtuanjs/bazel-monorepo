"use client";

import { Loader } from "@vtuanjsorg/ui";
import { useEffect, useState, type ReactNode } from "react";

import { AppLayout } from "@/components/AppLayout";
import { isAuthenticated } from "@/lib/auth";
import { onAuthLogout } from "@/lib/auth-channel";
import { redirectToIamLogin } from "@/lib/sso";

export default function PrivateLayout({ children }: { children: ReactNode }) {
  const [ready, setReady] = useState(false);

  // No local login page: an unauthenticated visitor is bounced to iam-web,
  // which authenticates them and redirects back to /callback with a code.
  useEffect(() => {
    if (!isAuthenticated()) {
      redirectToIamLogin();
      return;
    }
    setReady(true);
  }, []);

  // When another tab ends the session, send this one back to iam-web too.
  useEffect(() => onAuthLogout(() => redirectToIamLogin()), []);

  if (!ready) {
    return <Loader fullHeight />;
  }

  return <AppLayout>{children}</AppLayout>;
}
