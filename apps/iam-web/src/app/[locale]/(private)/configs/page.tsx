"use client";

import type { ConfigKeyMessage } from "@vtuanjsorg/api-client";
import { useTranslations } from "next-intl";

import { BaseTable, PageCard } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { testIds } from "@/testIds";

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

  const columns = buildConfigColumns({ t });

  return (
    <PageCard title={t("Nav.OrgConfigs")} data-testid={testIds.configsPage}>
      <BaseTable<ConfigKeyMessage>
        rowKey="id"
        error={error}
        loading={isLoading}
        columns={columns}
        dataSource={configs}
        data-testid={testIds.configsTable}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          onChange: onPaginationChange,
        }}
      />
    </PageCard>
  );
}
