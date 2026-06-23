"use client";

import { ArrowLeftOutlined, PlusOutlined } from "@ant-design/icons";
import type {
  RuleLabelFieldMessage,
  RuleMessage,
} from "@vtuanjsorg/api-client";
import {
  Button,
  Card,
  Descriptions,
  Flex,
  Skeleton,
  Space,
  Tag,
  Typography,
} from "antd";
import { ErrorResult } from "@vtuanjsorg/ui";
import { useTranslations } from "next-intl";
import { use, useState } from "react";

import { TableWithError } from "@/components/common";
import { freshRowClassName, usePageMeta } from "@/hooks";
import { Link } from "@/navigation";
import { formatTimestamp } from "@/utils/format";

import {
  type RuleFormValues,
  useRuleLabelDetail,
} from "../_logic/useRuleLabelDetail";
import {
  type FieldFormValues,
  useRuleLabelFields,
} from "../_logic/useRuleLabelFields";
import { valueToText } from "../_logic/value";
import { EvaluatePanel } from "../_ui/EvaluatePanel";
import { FieldFormModal } from "../_ui/FieldFormModal";
import { buildFieldColumns } from "../_ui/fieldColumns";
import { RuleFormModal } from "../_ui/RuleFormModal";
import { buildRuleColumns } from "../_ui/ruleColumns";

interface RuleLabelDetailPageProps {
  params: Promise<{ id: string }>;
}

export default function RuleLabelDetailPage({
  params,
}: RuleLabelDetailPageProps) {
  const { id } = use(params);
  const t = useTranslations();
  const tRules = useTranslations("Rules");

  const {
    label,
    isLoading,
    error,
    rules,
    pendingIds,
    isRulesLoading,
    createRule,
    updateRule,
    deleteRule,
    isCreating,
    isUpdating,
    isDeleting,
    evaluate,
    evaluateResult,
    isEvaluating,
  } = useRuleLabelDetail(id);

  const {
    fields,
    isFieldsLoading,
    operatorsByType,
    createField,
    updateField,
    deleteField,
    isCreating: isFieldCreating,
    isUpdating: isFieldUpdating,
    isDeleting: isFieldDeleting,
  } = useRuleLabelFields(id);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<RuleMessage | null>(null);
  const [fieldModalOpen, setFieldModalOpen] = useState(false);
  const [editingField, setEditingField] = useState<RuleLabelFieldMessage | null>(
    null,
  );

  usePageMeta("rules", [
    { title: tRules("Title"), href: "/rules" },
    { title: label?.name ?? id },
  ]);

  if (error) {
    return <ErrorResult error={error} title={t("Common.Error")} />;
  }

  const openCreate = () => {
    setEditing(null);
    setModalOpen(true);
  };

  const openEdit = (rule: RuleMessage) => {
    setEditing(rule);
    setModalOpen(true);
  };

  const handleSubmit = async (values: RuleFormValues) => {
    if (editing) {
      await updateRule(editing.id, values);
    } else {
      await createRule(values);
    }
    setModalOpen(false);
    setEditing(null);
  };

  const columns = buildRuleColumns({
    t,
    onEdit: openEdit,
    onDelete: deleteRule,
    isDeleting,
  });

  const openCreateField = () => {
    setEditingField(null);
    setFieldModalOpen(true);
  };

  const openEditField = (field: RuleLabelFieldMessage) => {
    setEditingField(field);
    setFieldModalOpen(true);
  };

  const handleFieldSubmit = async (values: FieldFormValues) => {
    if (editingField) {
      await updateField(editingField.id, values);
    } else {
      await createField(values);
    }
    setFieldModalOpen(false);
    setEditingField(null);
  };

  const fieldColumns = buildFieldColumns({
    t,
    onEdit: openEditField,
    onDelete: deleteField,
    isDeleting: isFieldDeleting,
  });

  const defaultOutput = valueToText(label?.defaultOutput);

  return (
    <Space
      direction="vertical"
      size="large"
      style={{ width: "100%" }}
      data-testid="rule-label-detail-page"
    >
      <Card>
        <Flex justify="space-between" align="center" style={{ marginBottom: 16 }}>
          <Space>
            <Link href="/rules">
              <Button icon={<ArrowLeftOutlined />}>
                {tRules("BackToLabels")}
              </Button>
            </Link>
            <Typography.Title level={3} style={{ margin: 0 }}>
              {label?.name ?? tRules("Title")}
            </Typography.Title>
          </Space>
        </Flex>

        {isLoading || !label ? (
          <Skeleton active paragraph={{ rows: 4 }} />
        ) : (
          <Descriptions bordered column={1} size="small">
            <Descriptions.Item label={tRules("Key")}>
              <Typography.Text code copyable>
                {label.key}
              </Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label={tRules("Description")}>
              {label.description || "-"}
            </Descriptions.Item>
            <Descriptions.Item label={tRules("ResultStrategy")}>
              <Tag>{label.resultStrategy || "FIRST_MATCH"}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label={tRules("DefaultOutput")}>
              {defaultOutput ? (
                <Typography.Text code>{defaultOutput}</Typography.Text>
              ) : (
                "-"
              )}
            </Descriptions.Item>
            <Descriptions.Item label={tRules("CreatedAt")}>
              {formatTimestamp(label.createdAt)}
            </Descriptions.Item>
            <Descriptions.Item label={tRules("UpdatedAt")}>
              {formatTimestamp(label.updatedAt)}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Card>

      <Card
        title={tRules("FieldsTitle")}
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={openCreateField}
            disabled={!label}
            data-testid="field-add-button"
          >
            {tRules("AddField")}
          </Button>
        }
      >
        <TableWithError<RuleLabelFieldMessage>
          rowKey="id"
          loading={isFieldsLoading}
          columns={fieldColumns}
          dataSource={fields}
          data-testid="fields-table"
          pagination={false}
        />
      </Card>

      <Card
        title={tRules("RulesTitle")}
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={openCreate}
            disabled={!label}
            data-testid="rule-add-button"
          >
            {tRules("AddRule")}
          </Button>
        }
      >
        <TableWithError<RuleMessage>
          rowKey="id"
          loading={isRulesLoading}
          columns={columns}
          dataSource={rules}
          data-testid="rules-detail-table"
          rowClassName={freshRowClassName(pendingIds)}
          pagination={false}
        />
      </Card>

      <Card title={tRules("EvaluateTitle")}>
        <EvaluatePanel
          onEvaluate={evaluate}
          result={evaluateResult}
          isEvaluating={isEvaluating}
        />
      </Card>

      <RuleFormModal
        open={modalOpen}
        rule={editing}
        fields={fields}
        operatorsByType={operatorsByType}
        confirmLoading={isCreating || isUpdating}
        onCancel={() => {
          setModalOpen(false);
          setEditing(null);
        }}
        onSubmit={handleSubmit}
      />

      <FieldFormModal
        open={fieldModalOpen}
        field={editingField}
        confirmLoading={isFieldCreating || isFieldUpdating}
        onCancel={() => {
          setFieldModalOpen(false);
          setEditingField(null);
        }}
        onSubmit={handleFieldSubmit}
      />
    </Space>
  );
}
