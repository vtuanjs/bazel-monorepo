"use client";

import { Button, Result } from "antd";
import { useTranslations } from "next-intl";

import { routes } from "@/config";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";

export default function NotFoundPage() {
  const t = useTranslations("NotFound");
  const tNav = useTranslations("Nav");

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
        data-testid={testIds.notFoundPage}
        status="404"
        title={t("Title")}
        subTitle={t("Message")}
        extra={
          <Link href={routes.dashboard} data-testid={testIds.notFoundDashboardLink}>
            <Button type="primary">{tNav("Dashboard")}</Button>
          </Link>
        }
      />
    </div>
  );
}
