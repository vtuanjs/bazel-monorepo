"use client";

import { Loader } from "@vtuanjsorg/ui";
import { useEffect, useState, type ReactNode } from "react";

import { AppLayout } from "@/components/AppLayout";
import { getToken, isAuthenticated } from "@/lib/auth";
import { onAuthLogout } from "@/lib/auth-channel";
import { refreshAccessToken } from "@/lib/refresh-token";
import { redirectToIamLogin } from "@/lib/sso";

export default function PrivateLayout({ children }: { children: ReactNode }) {
  const [ready, setReady] = useState(false);

  // No local login page: an unauthenticated visitor is bounced to iam-web,
  // which authenticates them and redirects back to /callback with a code.
  //
  // After a hard reload the in-memory access token is gone (unless persistence
  // is on). When the session is still alive we proactively mint a fresh token
  // via generateToken so downstream pages don't have to wait for the first RPC
  // to trigger the authInterceptor.
  useEffect(() => {
    if (!isAuthenticated()) {
      redirectToIamLogin();
      return;
    }

    if (!getToken()) {
      refreshAccessToken()
        .then((token) => {
          if (!token) {
            redirectToIamLogin();
            return;
          }
          setReady(true);
        })
        .catch(() => {
          redirectToIamLogin();
        });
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
