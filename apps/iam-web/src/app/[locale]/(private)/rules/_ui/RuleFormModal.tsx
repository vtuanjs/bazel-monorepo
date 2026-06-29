"use client";

import type {
  RuleLabelFieldMessage,
  RuleMessage,
} from "@vtuanjsorg/api-client";
import { Form, Input, InputNumber, Modal, Segmented, Switch, Typography } from "antd";
import { OrgSelect } from "./OrgSelect";
import { CelGuideModal } from "./CelGuideModal";
import { useTranslations } from "next-intl";
import { useCallback, useEffect, useState } from "react";

import { testIds } from "@/testIds";

import type { RuleFormValues } from "../_logic/useRuleLabelDetail";
import { isListOperator } from "../_logic/fieldTypes";
import { valueToJs } from "../_logic/value";
import {
  ClauseBuilder,
  type ClauseBuilderValue,
  type ClauseForm,
  type ClauseValue,
} from "./ClauseBuilder";

interface RuleFormModalProps {
  open: boolean;
  /** When set, the modal edits an existing rule; otherwise it creates one. */
  rule: RuleMessage | null;
  fields: RuleLabelFieldMessage[];
  operatorsByType: Record<string, string[]>;
  confirmLoading: boolean;
  onCancel: () => void;
  onSubmit: (values: RuleFormValues) => void | Promise<void>;
}

const EMPTY_BUILDER: ClauseBuilderValue = { logic: "AND", clauses: [] };

/** Convert a saved rule's stored clauses into the builder's editable shape. */
function ruleToBuilder(rule: RuleMessage): ClauseBuilderValue {
  return {
    logic: rule.clauseLogic || "AND",
    clauses: rule.clauses.map((c) => ({
      field: c.field,
      op: c.op,
      value: valueToJs(c.value) as ClauseValue,
    })),
  };
}

/** True when a clause has a usable value for its operator. */
function clauseHasValue(c: ClauseForm): boolean {
  if (isListOperator(c.op)) return Array.isArray(c.value) && c.value.length > 0;
  return c.value !== undefined && c.value !== null && c.value !== "";
}

/**
 * RuleFormModal renders the create/edit rule form. The condition is authored
 * either with the typed Builder (compiled to CEL server-side) or as raw CEL in
 * Advanced mode. Tenant scope, priority, output, enabled, and description round
 * out the form.
 */
export function RuleFormModal({
  open,
  rule,
  fields,
  operatorsByType,
  confirmLoading,
  onCancel,
  onSubmit,
}: RuleFormModalProps) {
  const t = useTranslations("Common");
  const tRules = useTranslations("Rules");
  const [form] = Form.useForm<RuleFormValues>();
  const [mode, setMode] = useState<"builder" | "advanced">("builder");
  const [celGuideOpen, setCelGuideOpen] = useState(false);
  const isEdit = Boolean(rule);

  // Derive mode before the open animation completes so the correct Form.Item
  // (builder vs conditionExpr) is already mounted when afterOpenChange fires
  // and calls setFieldsValue. Without this, the stale mode from the previous
  // session causes conditionExpr Form.Item to be unmounted at the time
  // setFieldsValue runs, and AntD (preserve={false}) discards the value.
  useEffect(() => {
    if (!open) return;
    const nextMode = rule
      ? rule.clauses.length > 0 ? "builder" : "advanced"
      : fields.length > 0 ? "builder" : "advanced";
    setMode(nextMode);
  }, [open, rule, fields]);

  const celLink = (
    <Typography.Link onClick={() => setCelGuideOpen(true)}>CEL</Typography.Link>
  );

  const handleAfterOpenChange = useCallback(
    (visible: boolean) => {
      if (!visible) return;
      if (rule) {
        const useBuilder = rule.clauses.length > 0;
        form.setFieldsValue({
          name: rule.name,
          orgId: rule.orgId,
          priority: rule.priority,
          conditionExpr: rule.conditionExpr,
          outputExpr: rule.outputExpr,
          enabled: rule.enabled,
          description: rule.description,
          mode: useBuilder ? "builder" : "advanced",
          builder: useBuilder ? ruleToBuilder(rule) : EMPTY_BUILDER,
        });
      } else {
        form.resetFields();
        const initialMode = fields.length > 0 ? "builder" : "advanced";
        form.setFieldsValue({
          priority: 50,
          enabled: true,
          mode: initialMode,
          builder: EMPTY_BUILDER,
          conditionExpr: "",
        });
      }
    },
    [rule, fields, form],
  );

  const handleOk = async () => {
    const values = await form.validateFields();
    await onSubmit({ ...values, mode });
  };

  return (
    <Modal
      open={open}
      data-testid={testIds.ruleModal}
      title={isEdit ? tRules("EditRule") : tRules("AddRule")}
      okText={isEdit ? t("Save") : t("Create")}
      cancelText={t("Cancel")}
      confirmLoading={confirmLoading}
      onOk={handleOk}
      onCancel={onCancel}
      afterOpenChange={handleAfterOpenChange}
      width={680}
      destroyOnHidden
      maskClosable={false}
    >
      <Form form={form} layout="vertical" preserve={false}>
        <Form.Item
          name="name"
          label={tRules("Name")}
          extra={isEdit ? tRules("RuleNameImmutable") : tRules("RuleNameHint")}
          rules={[
            { required: true, message: tRules("RuleNameRequired") },
            {
              pattern: /^[a-zA-Z][a-zA-Z0-9_]*$/,
              message: tRules("RuleNameInvalid"),
            },
          ]}
        >
          {/* name is set once on create and cannot be changed afterwards. */}
          <Input placeholder={tRules("RuleNamePlaceholder")} disabled={isEdit} />
        </Form.Item>
        <Form.Item
          name="orgId"
          label={tRules("OrgId")}
          extra={tRules("OrgIdHint")}
        >
          <OrgSelect />
        </Form.Item>
        <Form.Item
          name="priority"
          label={tRules("Priority")}
          extra={tRules("PriorityHint")}
        >
          <InputNumber min={0} style={{ width: "100%" }} />
        </Form.Item>

        <Form.Item
          label={<span>{tRules("ConditionExprLabel")} ({celLink})</span>}
          extra={tRules("BuilderHint")}
        >
          <Segmented
            value={mode}
            onChange={(v) => {
              setMode(v as "builder" | "advanced");
            }}
            options={[
              { label: tRules("Builder"), value: "builder" },
              { label: tRules("AdvancedCel"), value: "advanced" },
            ]}
            style={{ marginBottom: 12 }}
          />
        </Form.Item>

        {mode === "builder" ? (
          <Form.Item
            name="builder"
            rules={[
              {
                validator: async (_, value: ClauseBuilderValue) => {
                  if (mode !== "builder") return;
                  if (!value || value.clauses.length === 0) {
                    throw new Error(tRules("ClauseRequired"));
                  }
                  if (!value.clauses.every(clauseHasValue)) {
                    throw new Error(tRules("ValueRequired"));
                  }
                },
              },
            ]}
          >
            <ClauseBuilder fields={fields} operatorsByType={operatorsByType} />
          </Form.Item>
        ) : (
          <Form.Item
            name="conditionExpr"
            extra={tRules("ConditionExprHint")}
            rules={[
              {
                validator: async (_, value: string) => {
                  if (mode === "advanced" && !value?.trim()) {
                    throw new Error(tRules("ConditionRequired"));
                  }
                },
              },
            ]}
          >
            <Input.TextArea rows={2} placeholder="cart.total > 100" />
          </Form.Item>
        )}

        <Form.Item
          name="outputExpr"
          label={<span>{tRules("OutputExprLabel")} ({celLink})</span>}
          extra={tRules("OutputExprHint")}
          rules={[{ required: true, message: tRules("OutputRequired") }]}
        >
          <Input.TextArea rows={2} placeholder="0" />
        </Form.Item>
        <Form.Item
          name="enabled"
          label={tRules("Enabled")}
          valuePropName="checked"
        >
          <Switch />
        </Form.Item>
        <Form.Item name="description" label={tRules("Description")}>
          <Input.TextArea rows={2} placeholder={tRules("Description")} />
        </Form.Item>
      </Form>
      <CelGuideModal open={celGuideOpen} onClose={() => setCelGuideOpen(false)} />
    </Modal>
  );
}
