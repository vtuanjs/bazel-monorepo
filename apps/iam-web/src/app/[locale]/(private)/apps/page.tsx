"use client";

import { useQuery } from "@connectrpc/connect-query";
import { OrganizationQuery, type AppMessage } from "@vtuanjsorg/api-client";
import { Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { ErrorResult } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";

import { PageCard } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { testIds } from "@/testIds";

export default function AppsPage() {
  const t = useTranslations();

  usePageMeta("apps", [{ title: t("Nav.Apps") }]);

  const { data, isLoading, error } = useQuery(OrganizationQuery.listApps, {});

  const columns: ColumnsType<AppMessage> = [
    {
      title: t("Common.Id"),
      dataIndex: "id",
      key: "id",
      render: (id: string) => <Tag>{id}</Tag>,
    },
    {
      title: t("Common.Description"),
      dataIndex: "description",
      key: "description",
      render: (description: string) => (
        <Typography.Text>{description || "-"}</Typography.Text>
      ),
    },
  ];

  if (error) {
    return <ErrorResult error={error} title={t("Common.Error")} />;
  }

  return (
    <PageCard data-testid={testIds.appsPage} title={t("Nav.Apps")}>
      <Table<AppMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={data?.apps ?? []}
        pagination={false}
      />
    </PageCard>
  );
}
