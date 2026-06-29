"use client";

import type { FeatureFlagMessage } from "@vtuanjsorg/api-client";
import { useTranslations } from "next-intl";

import { BaseTable, PageCard } from "@/components/common";
import { freshRowClassName, usePageMeta } from "@/hooks";
import { testIds } from "@/testIds";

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

  const columns = buildFeatureFlagColumns({
    t,
    onEdit: openEdit,
  });

  return (
    <PageCard title={t("Nav.FeatureFlags")} data-testid={testIds.featureFlagsPage}>
      <BaseTable<FeatureFlagMessage>
        rowKey="id"
        error={error}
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
