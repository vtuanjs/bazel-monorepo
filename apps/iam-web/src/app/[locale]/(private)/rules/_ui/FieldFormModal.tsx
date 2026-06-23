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
 *
 * Options are managed as separate React state rather than via Form.List because
 * AntD Form.List does not reliably populate sub-field values when setFieldsValue
 * or initialValues is used while the items are not yet mounted.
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
  const [form] = Form.useForm<Omit<FieldFormValues, "options">>();
  const [fieldType, setFieldType] = useState<string>("STRING");
  const [options, setOptions] = useState<SelectOption[]>([]);
  const [optionsError, setOptionsError] = useState<string>("");
  const isEdit = Boolean(field);

  const handleAfterOpenChange = useCallback(
    (visible: boolean) => {
      if (!visible) return;
      if (field) {
        const opts = (valueToJs(field.options) as SelectOption[] | undefined) ?? [];
        setFieldType(field.fieldType);
        setOptions(opts);
        form.setFieldsValue({
          key: field.key,
          name: field.name,
          fieldType: field.fieldType,
          required: field.required,
          sortOrder: field.sortOrder,
        });
      } else {
        form.resetFields();
        setFieldType("STRING");
        setOptions([]);
        setOptionsError("");
        form.setFieldsValue({ fieldType: "STRING", required: false, sortOrder: 0 });
      }
    },
    [field, form],
  );

  const handleOk = async () => {
    const values = await form.validateFields();
    if (values.fieldType === "SELECT") {
      if (options.length === 0) {
        setOptionsError(tRules("OptionsRequired"));
        return;
      }
      if (options.some((o) => !o.value.trim())) {
        setOptionsError(tRules("OptionValue"));
        return;
      }
    }
    setOptionsError("");
    await onSubmit({ ...values, options });
  };

  const addOption = () => setOptions((prev) => [...prev, { value: "", label: "" }]);
  const removeOption = (i: number) => setOptions((prev) => prev.filter((_, idx) => idx !== i));
  const updateOption = (i: number, key: keyof SelectOption, val: string) =>
    setOptions((prev) => prev.map((o, idx) => (idx === i ? { ...o, [key]: val } : o)));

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
            onChange={(v) => {
              setFieldType(v);
              setOptionsError("");
            }}
            options={FIELD_TYPES.map((ft) => ({
              value: ft,
              label: typeLabel(tRules, ft),
            }))}
          />
        </Form.Item>

        {fieldType === "SELECT" && (
          <Form.Item
            label={tRules("FieldOptions")}
            extra={tRules("FieldOptionsHint")}
            validateStatus={optionsError ? "error" : ""}
            help={optionsError || undefined}
          >
            <Space direction="vertical" style={{ width: "100%" }}>
              {options.map((opt, i) => (
                <Space key={i} align="baseline">
                  <Input
                    placeholder={tRules("OptionValue")}
                    value={opt.value}
                    onChange={(e) => updateOption(i, "value", e.target.value)}
                  />
                  <Input
                    placeholder={tRules("OptionLabel")}
                    value={opt.label}
                    onChange={(e) => updateOption(i, "label", e.target.value)}
                  />
                  <MinusCircleOutlined onClick={() => removeOption(i)} />
                </Space>
              ))}
              <Button type="dashed" onClick={addOption} icon={<PlusOutlined />} block>
                {tRules("AddOption")}
              </Button>
            </Space>
          </Form.Item>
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
