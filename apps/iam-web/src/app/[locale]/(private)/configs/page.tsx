"use client";

import type { ConfigKeyMessage } from "@vtuanjsorg/api-client";
import { Table } from "antd";
import { ErrorResult } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";

import { PageCard } from "@/components/common";
import { usePageMeta } from "@/hooks";

import { useConfigList } from "./_logic/useConfigList";
import { buildConfigColumns } from "./_ui/columns";

export default function ConfigsPage() {
  const t = useTranslations();

  const {
    configs,
    total,
    page,
    pageSize,
    onPaginationChange,
    isLoading,
    error,
  } = useConfigList();

  usePageMeta("configs", [{ title: t("Nav.OrgConfigs") }]);

  if (error) {
    return <ErrorResult error={error} title={t("Common.Error")} />;
  }

  const columns = buildConfigColumns({ t });

  return (
    <PageCard title={t("Nav.OrgConfigs")} data-testid="configs-page">
      <Table<ConfigKeyMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={configs}
        data-testid="configs-table"
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: false,
          onChange: onPaginationChange,
        }}
      />
    </PageCard>
  );
}
