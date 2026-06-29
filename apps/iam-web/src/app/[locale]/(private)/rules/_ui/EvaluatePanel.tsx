"use client";

import { PlayCircleOutlined } from "@ant-design/icons";
import type { EvaluateLabelResponse, RuleMessage } from "@vtuanjsorg/api-client";
import { RuleQuery } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { Alert, Button, Form, Input, Select, Space, Typography } from "antd";
import { useState } from "react";
import { OrgSelect } from "./OrgSelect";
import { useTranslations } from "next-intl";

import type { JsonValue } from "@bufbuild/protobuf";

import { useConnectError } from "@/lib/connect-error";
import { testIds } from "@/testIds";
import {
  buildFactsFromExpr,
  isValidStructText,
  parseFactsText,
  valueToPretty,
  valueToJs,
} from "../_logic/value";

interface EvaluateFormValues {
  orgId: string;
  facts: string;
}

interface EvaluatePanelProps {
  labelKey: string;
  rules?: RuleMessage[];
}

function adjustForOp(value: JsonValue | undefined, op: string): unknown {
  if (value === null || value === undefined) return null;
  if (op === ">" && typeof value === "number") return value + 1;
  if (op === "<" && typeof value === "number") return value - 1;
  if ((op === "in" || op === "not_in") && Array.isArray(value)) {
    return (value as unknown[])[0] ?? null;
  }
  return value;
}

function buildExampleFromRule(rule: RuleMessage): Record<string, unknown> {
  // Advanced (CEL) rules carry no structured clauses — derive the example from
  // the raw condition expression instead.
  if (rule.clauses.length === 0) {
    return buildFactsFromExpr(rule.conditionExpr);
  }
  const facts: Record<string, unknown> = {};
  for (const clause of rule.clauses) {
    facts[clause.field] = adjustForOp(valueToJs(clause.value), clause.op);
  }
  return facts;
}

function conditionPreview(rule: RuleMessage): string {
  const expr = rule.conditionExpr;
  return expr.length > 45 ? expr.slice(0, 45) + "…" : expr;
}

export function EvaluatePanel({ labelKey, rules = [] }: EvaluatePanelProps) {
  const tRules = useTranslations("Rules");
  const handleError = useConnectError();
  const [form] = Form.useForm<EvaluateFormValues>();
  const [result, setResult] = useState<EvaluateLabelResponse | undefined>();
  const [fillRuleId, setFillRuleId] = useState<string | undefined>();

  const evaluateMutation = useMutation(RuleQuery.evaluateLabel, {
    onSuccess: (data) => setResult(data),
    onError: (err) => handleError(err),
  });

  const handleRun = async () => {
    const values = await form.validateFields();
    await evaluateMutation.mutateAsync({
      labelKey,
      orgId: values.orgId ?? "",
      facts: parseFactsText(values.facts ?? ""),
    });
  };

  const handleFillFromRule = (ruleId: string) => {
    const rule = rules.find((r) => r.id === ruleId);
    if (!rule) return;
    form.setFieldsValue({
      orgId: rule.orgId || undefined,
      facts: JSON.stringify(buildExampleFromRule(rule), null, 2) || "{}",
    });
    setFillRuleId(undefined);
  };

  const ruleOptions = rules.map((rule) => ({
    value: rule.id,
    label: `${rule.name || conditionPreview(rule)} · P${rule.priority} · ${rule.orgName || rule.orgId || tRules("Global")}`,
  }));

  return (
    <Space direction="vertical" size="middle" style={{ width: "100%" }}>
      <Form
        form={form}
        layout="vertical"
        initialValues={{ orgId: "", facts: "{}" }}
        data-testid={testIds.ruleEvaluateForm}
      >
        {ruleOptions.length > 0 && (
          <Form.Item label={tRules("FillFromRule")}>
            <Select
              value={fillRuleId}
              onChange={handleFillFromRule}
              placeholder={tRules("SelectRule")}
              options={ruleOptions}
              allowClear
              showSearch
              filterOption={(input, option) =>
                String(option?.label ?? "")
                  .toLowerCase()
                  .includes(input.toLowerCase())
              }
              style={{ width: "100%" }}
            />
          </Form.Item>
        )}
        <Form.Item
          name="orgId"
          label={tRules("OrgId")}
          extra={tRules("EvaluateOrgHint")}
        >
          <OrgSelect />
        </Form.Item>
        <Form.Item
          name="facts"
          label={tRules("Facts")}
          extra={tRules("FactsHint")}
          rules={[
            {
              validator: (_, value: string) =>
                isValidStructText(value ?? "")
                  ? Promise.resolve()
                  : Promise.reject(new Error(tRules("InvalidJson"))),
            },
          ]}
        >
          <Input.TextArea rows={4} placeholder={'{"cart": {"total": 150}}'} />
        </Form.Item>
        <Button
          type="primary"
          icon={<PlayCircleOutlined />}
          loading={evaluateMutation.isPending}
          onClick={handleRun}
          data-testid={testIds.ruleEvaluateRun}
        >
          {tRules("RunEvaluate")}
        </Button>
      </Form>

      {result ? (
        <div data-testid={testIds.ruleEvaluateResult}>
          {result.matched ? (
            <Alert
              type="success"
              showIcon
              message={tRules("Matched")}
              description={
                <Space direction="vertical" size={4}>
                  <Typography.Text>
                    {tRules("MatchedRule")}:{" "}
                    <Typography.Text strong copyable>
                      {result.ruleName || result.ruleId}
                    </Typography.Text>
                  </Typography.Text>
                  <Typography.Text>
                    {tRules("Output")}:{" "}
                    <Typography.Text code>
                      {valueToPretty(result.output)}
                    </Typography.Text>
                  </Typography.Text>
                </Space>
              }
            />
          ) : (
            <Alert
              type="info"
              showIcon
              message={tRules("NoMatch")}
              description={
                <Typography.Text>
                  {tRules("Output")}:{" "}
                  <Typography.Text code>
                    {valueToPretty(result.output)}
                  </Typography.Text>
                </Typography.Text>
              }
            />
          )}
        </div>
      ) : null}
    </Space>
  );
}
