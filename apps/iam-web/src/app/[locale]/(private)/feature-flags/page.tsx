"use client";

import type { FeatureFlagMessage } from "@vtuanjsorg/api-client";
import { Table } from "antd";
import { ErrorResult } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";

import { PageCard } from "@/components/common";
import { freshRowClassName, usePageMeta } from "@/hooks";

import { useFeatureFlags } from "./_logic/useFeatureFlags";
import { buildFeatureFlagColumns } from "./_ui/columns";
import { EditFlagModal } from "./_ui/EditFlagModal";

export default function FeatureFlagsPage() {
  const t = useTranslations();
  const {
    featureFlags,
    pendingIds,
    total,
    page,
    pageSize,
    onPaginationChange,
    isLoading,
    error,
    editing,
    openEdit,
    closeEdit,
    saveEdit,
    isUpdating,
  } = useFeatureFlags();

  usePageMeta("feature-flags", [{ title: t("Nav.FeatureFlags") }]);

  if (error) {
    return <ErrorResult error={error} title={t("Common.Error")} />;
  }

  const columns = buildFeatureFlagColumns({
    t,
    onEdit: openEdit,
  });

  return (
    <PageCard title={t("Nav.FeatureFlags")} data-testid="feature-flags-page">
      <Table<FeatureFlagMessage>
        rowKey="id"
        loading={isLoading}
        columns={columns}
        dataSource={featureFlags}
        rowClassName={freshRowClassName(pendingIds)}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          onChange: onPaginationChange,
        }}
      />

      <EditFlagModal
        flag={editing}
        open={editing !== null}
        confirmLoading={isUpdating}
        onSave={saveEdit}
        onCancel={closeEdit}
        t={t}
      />
    </PageCard>
  );
}
