"use client";

import { PlayCircleOutlined } from "@ant-design/icons";
import type { EvaluateLabelResponse } from "@vtuanjsorg/api-client";
import { Alert, Button, Form, Input, Space, Typography } from "antd";
import { TenantSelect } from "./TenantSelect";
import { useTranslations } from "next-intl";

import { isValidStructText, valueToPretty } from "../_logic/value";

interface EvaluateFormValues {
  tenantId: string;
  facts: string;
}

interface EvaluatePanelProps {
  onEvaluate: (tenantId: string, factsText: string) => void | Promise<unknown>;
  result?: EvaluateLabelResponse;
  isEvaluating: boolean;
}

/**
 * EvaluatePanel is the rule-label tester: it runs EvaluateLabel against a facts
 * JSON object and shows whether a rule matched plus the returned output.
 */
export function EvaluatePanel({
  onEvaluate,
  result,
  isEvaluating,
}: EvaluatePanelProps) {
  const tRules = useTranslations("Rules");
  const [form] = Form.useForm<EvaluateFormValues>();

  const handleRun = async () => {
    const values = await form.validateFields();
    await onEvaluate(values.tenantId ?? "", values.facts ?? "");
  };

  return (
    <Space direction="vertical" size="middle" style={{ width: "100%" }}>
      <Form
        form={form}
        layout="vertical"
        initialValues={{ tenantId: "", facts: "{}" }}
        data-testid="rule-evaluate-form"
      >
        <Form.Item
          name="tenantId"
          label={tRules("TenantId")}
          extra={tRules("EvaluateTenantHint")}
        >
          <TenantSelect />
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
          loading={isEvaluating}
          onClick={handleRun}
          data-testid="rule-evaluate-run"
        >
          {tRules("RunEvaluate")}
        </Button>
      </Form>

      {result ? (
        <div data-testid="rule-evaluate-result">
          {result.matched ? (
            <Alert
              type="success"
              showIcon
              message={tRules("Matched")}
              description={
                <Space direction="vertical" size={4}>
                  <Typography.Text>
                    {tRules("MatchedRule")}:{" "}
                    <Typography.Text code copyable>
                      {result.ruleId}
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
