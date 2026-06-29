"use client";

import { create } from "@bufbuild/protobuf";
import { AuthQuery, UserMessageSchema } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, Spin } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useRef } from "react";

import { queryParams, routes } from "@/config";
import { setSessionExpires, setToken, setTokenExpires } from "@/lib/auth";
import { isInternalPath } from "@/lib/callback-url";
import { connectMessage } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";
import { useRouter } from "@/navigation";
import { testIds } from "@/testIds";

// Exchanges the ?code query param for a session at request time.
export const dynamic = "force-dynamic";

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
  const { setCurrentUser } = useCommon();
  const searchParams = useSearchParams();
  const triggered = useRef(false);

  const code = searchParams.get(queryParams.code) ?? "";
  const callbackUrl = searchParams.get(queryParams.callbackUrl);

  const exchangeMutation = useMutation(AuthQuery.loginByCode, {
    onSuccess: (res) => {
      setToken(res.token);
      setTokenExpires(res.expired);
      // The refresh token arrives as an HttpOnly cookie; track only its expiry.
      setSessionExpires(res.refreshTokenExpired);
      setCurrentUser(
        create(UserMessageSchema, {
          id: res.id,
          name: res.name,
          email: res.email,
          role: res.role,
          changePassRequired: res.changePassRequired,
        }),
      );
      const dest = isInternalPath(callbackUrl) ? callbackUrl : routes.dashboard;
      router.replace(dest);
    },
    onError: (err) => {
      message.error(connectMessage(err, t("Auth.SessionExpired")));
      router.replace(routes.login);
    },
  });

  const { mutate } = exchangeMutation;

  useEffect(() => {
    if (triggered.current) return;
    triggered.current = true;
    if (!code) {
      router.replace(routes.login);
      return;
    }
    mutate({ code });
  }, [code, mutate, router]);

  return (
    <div
      data-testid={testIds.tokenPage}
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
