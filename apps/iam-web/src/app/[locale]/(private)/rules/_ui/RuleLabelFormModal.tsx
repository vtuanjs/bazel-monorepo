"use client";

import type { RuleLabelMessage } from "@vtuanjsorg/api-client";
import { Form, Input, Modal } from "antd";
import { useTranslations } from "next-intl";
import { useCallback } from "react";

import { testIds } from "@/testIds";

import type { RuleLabelFormValues } from "../_logic/useRuleLabels";
import { isValidValueText, valueToText } from "../_logic/value";

interface RuleLabelFormModalProps {
  open: boolean;
  /** When set, the modal edits an existing label; otherwise it creates one. */
  label: RuleLabelMessage | null;
  confirmLoading: boolean;
  onCancel: () => void;
  onSubmit: (values: RuleLabelFormValues) => void | Promise<void>;
}

/**
 * RuleLabelFormModal renders the create/edit rule-label form. In edit mode the
 * immutable `key` field is hidden (UpdateRuleLabel does not accept it).
 */
export function RuleLabelFormModal({
  open,
  label,
  confirmLoading,
  onCancel,
  onSubmit,
}: RuleLabelFormModalProps) {
  const t = useTranslations("Common");
  const tRules = useTranslations("Rules");
  const [form] = Form.useForm<RuleLabelFormValues>();
  const isEdit = Boolean(label);

  const handleAfterOpenChange = useCallback(
    (visible: boolean) => {
      if (!visible) return;
      if (label) {
        form.setFieldsValue({
          key: label.key,
          name: label.name,
          description: label.description,
          resultStrategy: label.resultStrategy || "FIRST_MATCH",
          defaultOutput: valueToText(label.defaultOutput),
        });
      } else {
        form.resetFields();
        form.setFieldsValue({ resultStrategy: "FIRST_MATCH" });
      }
    },
    [label, form],
  );

  const handleOk = async () => {
    const values = await form.validateFields();
    await onSubmit(values);
  };

  return (
    <Modal
      open={open}
      data-testid={testIds.ruleLabelModal}
      title={isEdit ? tRules("EditLabel") : tRules("CreateLabel")}
      okText={isEdit ? t("Save") : t("Create")}
      cancelText={t("Cancel")}
      confirmLoading={confirmLoading}
      onOk={handleOk}
      onCancel={onCancel}
      afterOpenChange={handleAfterOpenChange}
      destroyOnHidden
      maskClosable={false}
    >
      <Form form={form} layout="vertical" preserve={false}>
        {!isEdit && (
          <Form.Item
            name="key"
            label={tRules("Key")}
            extra={tRules("KeyHint")}
            rules={[{ required: true, message: tRules("KeyRequired") }]}
          >
            <Input placeholder="shipping_fee" />
          </Form.Item>
        )}
        <Form.Item
          name="name"
          label={tRules("Name")}
          rules={[{ required: true, message: tRules("NameRequired") }]}
        >
          <Input placeholder={tRules("Name")} />
        </Form.Item>
        <Form.Item name="description" label={tRules("Description")}>
          <Input.TextArea rows={2} placeholder={tRules("Description")} />
        </Form.Item>
        <Form.Item name="resultStrategy" label={tRules("ResultStrategy")}>
          <Input disabled />
        </Form.Item>
        <Form.Item
          name="defaultOutput"
          label={tRules("DefaultOutput")}
          extra={tRules("DefaultOutputHint")}
          rules={[
            {
              validator: (_, value: string) =>
                isValidValueText(value ?? "")
                  ? Promise.resolve()
                  : Promise.reject(new Error(tRules("InvalidJson"))),
            },
          ]}
        >
          <Input.TextArea rows={2} placeholder={'{"fee": 0}'} />
        </Form.Item>
      </Form>
    </Modal>
  );
}
