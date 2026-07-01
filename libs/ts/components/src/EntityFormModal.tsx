"use client";

// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import { DatePicker, Form, Input, InputNumber, Modal, Select, Switch } from "antd";
import type { FormInstance } from "antd";

export interface FieldOption {
  label: string;
  value: string;
}

export interface FieldDef {
  name: string;
  label: string;
  type?: "text" | "number" | "textarea" | "select" | "date" | "switch";
  required?: boolean;
  options?: FieldOption[];
  placeholder?: string;
  /** A number-input suffix (e.g. "kg", "m³"). */
  suffix?: string;
}

interface EntityFormModalProps {
  open: boolean;
  title: string;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  form: FormInstance<any>;
  fields: FieldDef[];
  onOk: () => void;
  onCancel: () => void;
  /** Forwarded to AntD Modal — fires after the open/close transition finishes, so `form.setFieldsValue` (called from there) reliably lands on a mounted Form. */
  afterOpenChange?: (open: boolean) => void;
  confirmLoading?: boolean;
  "data-testid"?: string;
  okText?: string;
  cancelText?: string;
}

function renderInput(field: FieldDef) {
  switch (field.type) {
    case "number":
      return (
        <InputNumber
          style={{ width: "100%" }}
          placeholder={field.placeholder}
          addonAfter={field.suffix}
        />
      );
    case "textarea":
      return <Input.TextArea rows={3} placeholder={field.placeholder} />;
    case "select":
      return <Select options={field.options ?? []} placeholder={field.placeholder} allowClear />;
    case "date":
      return <DatePicker style={{ width: "100%" }} />;
    case "switch":
      return <Switch />;
    default:
      return <Input placeholder={field.placeholder} />;
  }
}

/**
 * EntityFormModal renders a create/edit form from a flat field definition list.
 * Pages describe their fields declaratively rather than hand-rolling a modal.
 */
export function EntityFormModal({
  open,
  title,
  form,
  fields,
  onOk,
  onCancel,
  afterOpenChange,
  confirmLoading,
  "data-testid": testId,
  okText,
  cancelText,
}: EntityFormModalProps) {
  return (
    <Modal
      open={open}
      title={title}
      onOk={onOk}
      onCancel={onCancel}
      {...(afterOpenChange !== undefined ? { afterOpenChange } : {})}
      {...(confirmLoading !== undefined ? { confirmLoading } : {})}
      destroyOnHidden
      {...(okText !== undefined ? { okText } : {})}
      {...(cancelText !== undefined ? { cancelText } : {})}
      data-testid={testId}
    >
      <Form form={form} layout="vertical" preserve={false}>
        {fields.map((field) => (
          <Form.Item
            key={field.name}
            name={field.name}
            label={field.label}
            {...(field.type === "switch" ? { valuePropName: "checked" } : {})}
            {...(field.required
              ? { rules: [{ required: true, message: `${field.label} is required` }] }
              : {})}
          >
            {renderInput(field)}
          </Form.Item>
        ))}
      </Form>
    </Modal>
  );
}
