"use client";

import { create } from "@bufbuild/protobuf";
import { AuthQuery, UserMessageSchema } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Spin } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useRef } from "react";

import {
  setRefreshToken,
  setRefreshTokenExpires,
  setToken,
  setTokenExpires,
} from "@/lib/auth";
import { connectMessage } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";
import { useRouter } from "@/navigation";

// Exchanges the ?code query param for a session at request time.
export const dynamic = "force-dynamic";

/**
 * isInternalPath guards against open-redirects: only same-origin relative
 * callback paths are honored; anything else falls back to the dashboard.
 */
function isInternalPath(path: string | null): path is string {
  return !!path && path.startsWith("/") && !path.startsWith("//");
}

export default function TokenPage() {
  // useSearchParams requires a Suspense boundary to avoid a CSR bailout at build.
  return (
    <Suspense fallback={<Spin size="large" />}>
      <TokenExchange />
    </Suspense>
  );
}

function TokenExchange() {
  const t = useTranslations();
  const router = useRouter();
  const { message } = App.useApp();
  const { setUserInfo } = useCommon();
  const searchParams = useSearchParams();
  const triggered = useRef(false);

  const code = searchParams.get("code") ?? "";
  const callbackUrl = searchParams.get("callbackUrl");

  const exchangeMutation = useMutation(AuthQuery.loginByCode, {
    onSuccess: (res) => {
      setToken(res.token);
      setTokenExpires(res.expired);
      if (res.refreshToken) {
        setRefreshToken(res.refreshToken);
        setRefreshTokenExpires(res.refreshTokenExpired);
      }
      setUserInfo(
        create(UserMessageSchema, {
          id: res.id,
          name: res.name,
          email: res.email,
          role: res.role,
          changePassRequired: res.changePassRequired,
        }),
      );
      const dest = isInternalPath(callbackUrl) ? callbackUrl : "/dashboard";
      router.replace(dest);
    },
    onError: (err) => {
      message.error(connectMessage(err, t("Auth.SessionExpired")));
      router.replace("/login");
    },
  });

  const { mutate } = exchangeMutation;

  useEffect(() => {
    if (triggered.current) return;
    triggered.current = true;
    if (!code) {
      router.replace("/login");
      return;
    }
    mutate({ code });
  }, [code, mutate, router]);

  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        minHeight: "100vh",
      }}
    >
      <Spin size="large" tip={t("Auth.SigningIn")}>
        <div style={{ minHeight: 80, width: 80 }} />
      </Spin>
    </div>
  );
}
