"use client";

import { UserQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { Button, Result, Spin } from "antd";
import { useTranslations } from "next-intl";
import { useParams } from "next/navigation";
import { useEffect, useRef } from "react";

import { routes } from "@/config";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";

export default function VerifyPage() {
  const t = useTranslations();
  const params = useParams<{ code: string }>();
  const code = decodeURIComponent(params?.code ?? "");
  const triggered = useRef(false);

  const verifyMutation = useMutation(UserQuery.verifyEmail);
  const { mutate } = verifyMutation;

  useEffect(() => {
    if (triggered.current || !code) return;
    triggered.current = true;
    mutate({ code });
  }, [code, mutate]);

  if (!code) {
    return (
      <Result
        data-testid={testIds.verifyInvalid}
        status="error"
        title={t("Auth.InvalidVerificationLink")}
        extra={
          <Link href={routes.login}>
            <Button type="primary">{t("Common.Login")}</Button>
          </Link>
        }
      />
    );
  }

  if (verifyMutation.isError) {
    return (
      <Result
        data-testid={testIds.verifyFailed}
        status="error"
        title={t("Auth.VerificationFailed")}
        subTitle={verifyMutation.error?.message}
        extra={
          <Link href={routes.resend}>
            <Button type="primary">{t("Auth.ResendVerification")}</Button>
          </Link>
        }
      />
    );
  }

  if (verifyMutation.isSuccess) {
    return (
      <Result
        data-testid={testIds.verifySuccess}
        status="success"
        title={t("Auth.EmailVerified")}
        subTitle={t("Auth.EmailVerifiedHint")}
        extra={
          <Link href={routes.login}>
            <Button type="primary">{t("Common.Login")}</Button>
          </Link>
        }
      />
    );
  }

  return (
    <div style={{ textAlign: "center", padding: "48px 0" }} data-testid={testIds.verifyLoading}>
      <Spin size="large" tip={t("Auth.VerifyingEmail")}>
        <div style={{ minHeight: 80 }} />
      </Spin>
    </div>
  );
}
