"use client";

import { useEffect } from "react";
import { Form, Input, Modal, Switch, Typography } from "antd";
import type { FeatureFlagMessage } from "@vtuanjsorg/api-client";

import { OrgPicker } from "./OrgPicker";

export interface EditFlagFormValues {
  description: string;
  enabled: boolean;
  inverse: boolean;
  orgIds: string[];
}

interface EditFlagModalProps {
  flag: FeatureFlagMessage | null;
  open: boolean;
  confirmLoading: boolean;
  onSave: (values: EditFlagFormValues) => void;
  onCancel: () => void;
  // Method-signature form so a narrower-keyed next-intl translator is assignable.
  t(key: string): string;
}

/**
 * EditFlagModal edits a feature flag in one place: description, the enabled
 * switch, the allowlist/denylist mode (`inverse`), and the org membership
 * picker. All four are persisted via a single UpdateFeatureFlag call — org_ids
 * is a full replace, so the picker submits the complete desired list.
 */
export function EditFlagModal({
  flag,
  open,
  confirmLoading,
  onSave,
  onCancel,
  t,
}: EditFlagModalProps) {
  const [form] = Form.useForm<EditFlagFormValues>();

  useEffect(() => {
    if (flag) {
      form.setFieldsValue({
        description: flag.description,
        enabled: flag.enabled,
        inverse: flag.inverse,
        orgIds: flag.orgIds,
      });
    }
  }, [flag, form]);

  const handleOk = async () => {
    const values = await form.validateFields();
    onSave({
      description: values.description ?? "",
      enabled: values.enabled,
      inverse: values.inverse,
      orgIds: values.orgIds ?? [],
    });
  };

  return (
    <Modal
      data-testid="feature-flag-edit-modal"
      title={t("FeatureFlags.EditFlag")}
      open={open}
      okText={t("Common.Save")}
      cancelText={t("Common.Cancel")}
      confirmLoading={confirmLoading}
      onOk={handleOk}
      onCancel={onCancel}
      destroyOnHidden
    >
      <Typography.Paragraph type="secondary">{flag?.name}</Typography.Paragraph>
      <Form form={form} layout="vertical">
        <Form.Item name="description" label={t("Common.Description")}>
          <Input.TextArea rows={3} />
        </Form.Item>
        <Form.Item
          name="enabled"
          label={t("FeatureFlags.Enabled")}
          valuePropName="checked"
        >
          <Switch />
        </Form.Item>
        <Form.Item
          name="inverse"
          label={t("FeatureFlags.Mode")}
          valuePropName="checked"
          extra={t("FeatureFlags.InverseHint")}
        >
          <Switch
            checkedChildren={t("FeatureFlags.Denylist")}
            unCheckedChildren={t("FeatureFlags.Allowlist")}
          />
        </Form.Item>
        <Form.Item name="orgIds" label={t("FeatureFlags.Orgs")}>
          <OrgPicker
            featureFlagId={flag?.id ?? ""}
            placeholder={t("FeatureFlags.SelectOrgs")}
            data-testid="feature-flag-org-picker"
          />
        </Form.Item>
      </Form>
    </Modal>
  );
}
