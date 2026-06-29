"use client";

import { Button, Result, Spin } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense } from "react";

import { routes } from "@/config";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";

// Reads the optional ?message query param at request time.
export const dynamic = "force-dynamic";

export default function SuccessPage() {
  // useSearchParams requires a Suspense boundary to avoid a CSR bailout at build.
  return (
    <Suspense fallback={<Spin />}>
      <SuccessResult />
    </Suspense>
  );
}

function SuccessResult() {
  const t = useTranslations();
  const searchParams = useSearchParams();
  const customMessage = searchParams.get("message");

  return (
    <Result
      data-testid={testIds.successPage}
      status="success"
      title={customMessage || t("Common.Success")}
      subTitle={t("Auth.SuccessHint")}
      extra={
        <Link href={routes.login} data-testid={testIds.successLoginLink}>
          <Button type="primary">{t("Common.Login")}</Button>
        </Link>
      }
    />
  );
}
