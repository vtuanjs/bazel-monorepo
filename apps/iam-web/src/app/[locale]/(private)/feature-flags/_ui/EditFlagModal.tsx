"use client";

import { useEffect } from "react";
import { Form, Input, Modal, Switch, Typography } from "antd";
import type { FeatureFlagMessage } from "@vtuanjsorg/api-client";

import type { AppTranslations } from "@/lib/i18n-types";
import { testIds } from "@/testIds";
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
  t: AppTranslations;
}

export function EditFlagModal({
  flag,
  open,
  confirmLoading,
  onSave,
  onCancel,
  t,
}: EditFlagModalProps) {
  const [form] = Form.useForm<EditFlagFormValues>();
  const enabled = Form.useWatch("enabled", form);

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
      data-testid={testIds.featureFlagEditModal}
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
          <Input.TextArea rows={3} disabled />
        </Form.Item>
        <Form.Item
          name="enabled"
          label={t("FeatureFlags.Enabled")}
          valuePropName="checked"
        >
          <Switch />
        </Form.Item>
        {enabled && (
          <>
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
                data-testid={testIds.featureFlagOrgPicker}
              />
            </Form.Item>
          </>
        )}
      </Form>
    </Modal>
  );
}
