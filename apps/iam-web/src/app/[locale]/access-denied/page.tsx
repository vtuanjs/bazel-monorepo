"use client";

import { Button, Result } from "antd";
import { useTranslations } from "next-intl";

import { routes } from "@/config";
import { Link } from "@/navigation";

export default function AccessDeniedPage() {
  const t = useTranslations("Auth");
  const tCommon = useTranslations("Common");

  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        minHeight: "100vh",
      }}
    >
      <Result
        data-testid="access-denied-page"
        status="403"
        title={t("AccessDenied")}
        subTitle={t("AccessDeniedMessage")}
        extra={
          <Link href={routes.login} data-testid="access-denied-login-link">
            <Button type="primary">{tCommon("Login")}</Button>
          </Link>
        }
      />
    </div>
  );
}
