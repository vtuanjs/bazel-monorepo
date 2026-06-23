"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { RuleLabelMessage } from "@vtuanjsorg/api-client";
import { Button, Typography } from "antd";
import { useTranslations } from "next-intl";
import { useState } from "react";

import { PageCard, TableWithError } from "@/components/common";
import { freshRowClassName, usePageMeta } from "@/hooks";

import {
  type RuleLabelFormValues,
  useRuleLabels,
} from "./_logic/useRuleLabels";
import { buildLabelColumns } from "./_ui/labelColumns";
import { RuleLabelFormModal } from "./_ui/RuleLabelFormModal";

export default function RulesPage() {
  const t = useTranslations();
  const tRules = useTranslations("Rules");

  const {
    ruleLabels,
    pendingIds,
    isLoading,
    error,
    createLabel,
    updateLabel,
    deleteLabel,
    isCreating,
    isUpdating,
    isDeleting,
  } = useRuleLabels();

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<RuleLabelMessage | null>(null);

  usePageMeta("rules", [{ title: tRules("Title") }]);

  const openCreate = () => {
    setEditing(null);
    setModalOpen(true);
  };

  const openEdit = (label: RuleLabelMessage) => {
    setEditing(label);
    setModalOpen(true);
  };

  const handleSubmit = async (values: RuleLabelFormValues) => {
    if (editing) {
      await updateLabel(editing.id, values);
    } else {
      await createLabel(values);
    }
    setModalOpen(false);
    setEditing(null);
  };

  const columns = buildLabelColumns({
    t,
    onEdit: openEdit,
    onDelete: deleteLabel,
    isDeleting,
  });

  return (
    <PageCard
      data-testid="rules-page"
      title={tRules("Title")}
      action={
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={openCreate}
          data-testid="rules-create-button"
        >
          {tRules("CreateLabel")}
        </Button>
      }
    >
      <Typography.Paragraph type="secondary">
        {tRules("Subtitle")}
      </Typography.Paragraph>

      <TableWithError<RuleLabelMessage>
        rowKey="id"
        error={error}
        loading={isLoading}
        columns={columns}
        dataSource={ruleLabels}
        data-testid="rules-table"
        rowClassName={freshRowClassName(pendingIds)}
        pagination={false}
      />

      <RuleLabelFormModal
        open={modalOpen}
        label={editing}
        confirmLoading={isCreating || isUpdating}
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onSubmit={handleSubmit}
      />
    </PageCard>
  );
}
