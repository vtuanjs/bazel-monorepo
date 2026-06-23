"use client";

import { MinusCircleOutlined, PlusOutlined } from "@ant-design/icons";
import type { RuleLabelFieldMessage } from "@vtuanjsorg/api-client";
import {
  Button,
  Form,
  Input,
  InputNumber,
  Modal,
  Select,
  Space,
  Switch,
} from "antd";
import { useTranslations } from "next-intl";
import { useCallback, useState } from "react";

import { FIELD_TYPES, type SelectOption } from "../_logic/fieldTypes";
import type { FieldFormValues } from "../_logic/useRuleLabelFields";
import { valueToJs } from "../_logic/value";

/** Translated display label for a field type (literal keys for typed t). */
function typeLabel(tRules: ReturnType<typeof useTranslations>, ft: string): string {
  switch (ft) {
    case "ORG":
      return tRules("TypeOrg");
    case "NUMBER":
      return tRules("TypeNumber");
    case "STRING":
      return tRules("TypeString");
    case "BOOL":
      return tRules("TypeBool");
    case "SELECT":
      return tRules("TypeSelect");
    default:
      return ft;
  }
}

interface FieldFormModalProps {
  open: boolean;
  /** When set, the modal edits an existing field; otherwise it creates one. */
  field: RuleLabelFieldMessage | null;
  confirmLoading: boolean;
  onCancel: () => void;
  onSubmit: (values: FieldFormValues) => void | Promise<void>;
}

/**
 * FieldFormModal creates/edits a label's typed field: key (immutable on edit),
 * display label, type, required flag, sort order, and — for SELECT — the list
 * of allowed options.
 */
export function FieldFormModal({
  open,
  field,
  confirmLoading,
  onCancel,
  onSubmit,
}: FieldFormModalProps) {
  const t = useTranslations("Common");
  const tRules = useTranslations("Rules");
  const [form] = Form.useForm<FieldFormValues>();
  const [fieldType, setFieldType] = useState<string>("STRING");
  const isEdit = Boolean(field);

  const handleAfterOpenChange = useCallback(
    (visible: boolean) => {
      if (!visible) return;
      if (field) {
        const opts = (valueToJs(field.options) as SelectOption[] | undefined) ?? [];
        setFieldType(field.fieldType);
        form.setFieldsValue({
          key: field.key,
          name: field.name,
          fieldType: field.fieldType,
          required: field.required,
          sortOrder: field.sortOrder,
          options: opts,
        });
      } else {
        form.resetFields();
        setFieldType("STRING");
        form.setFieldsValue({
          fieldType: "STRING",
          required: false,
          sortOrder: 0,
          options: [],
        });
      }
    },
    [field, form],
  );

  const handleOk = async () => {
    const values = await form.validateFields();
    await onSubmit({ ...values, options: values.options ?? [] });
  };

  return (
    <Modal
      open={open}
      data-testid="rule-field-modal"
      title={isEdit ? tRules("EditField") : tRules("AddField")}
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
        <Form.Item
          name="key"
          label={tRules("FieldKey")}
          extra={tRules("FieldKeyHint")}
          rules={[{ required: true, message: tRules("FieldKeyRequired") }]}
        >
          <Input placeholder="price" disabled={isEdit} />
        </Form.Item>
        <Form.Item
          name="name"
          label={tRules("FieldName")}
          rules={[{ required: true, message: tRules("FieldNameRequired") }]}
        >
          <Input placeholder={tRules("FieldName")} />
        </Form.Item>
        <Form.Item
          name="fieldType"
          label={tRules("FieldType")}
          rules={[{ required: true, message: tRules("FieldTypeRequired") }]}
        >
          <Select
            onChange={(v) => setFieldType(v)}
            options={FIELD_TYPES.map((ft) => ({
              value: ft,
              label: typeLabel(tRules, ft),
            }))}
          />
        </Form.Item>

        {fieldType === "SELECT" && (
          <Form.List
            name="options"
            rules={[
              {
                validator: async (_, value: SelectOption[]) => {
                  if (!value || value.length === 0) {
                    return Promise.reject(new Error(tRules("OptionsRequired")));
                  }
                },
              },
            ]}
          >
            {(fields, { add, remove }, { errors }) => (
              <Form.Item label={tRules("FieldOptions")} extra={tRules("FieldOptionsHint")}>
                <Space direction="vertical" style={{ width: "100%" }}>
                  {fields.map((f) => (
                    <Space key={f.key} align="baseline">
                      <Form.Item
                        name={[f.name, "value"]}
                        noStyle
                        rules={[{ required: true, message: tRules("OptionValue") }]}
                      >
                        <Input placeholder={tRules("OptionValue")} />
                      </Form.Item>
                      <Form.Item name={[f.name, "label"]} noStyle>
                        <Input placeholder={tRules("OptionLabel")} />
                      </Form.Item>
                      <MinusCircleOutlined onClick={() => remove(f.name)} />
                    </Space>
                  ))}
                  <Button
                    type="dashed"
                    onClick={() => add({ value: "", label: "" })}
                    icon={<PlusOutlined />}
                    block
                  >
                    {tRules("AddOption")}
                  </Button>
                  <Form.ErrorList errors={errors} />
                </Space>
              </Form.Item>
            )}
          </Form.List>
        )}

        <Space size="large">
          <Form.Item
            name="required"
            label={tRules("FieldRequired")}
            valuePropName="checked"
          >
            <Switch />
          </Form.Item>
          <Form.Item name="sortOrder" label={tRules("FieldSortOrder")}>
            <InputNumber min={0} />
          </Form.Item>
        </Space>
      </Form>
    </Modal>
  );
}
