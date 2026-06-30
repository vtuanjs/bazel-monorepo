"use client";

import type { AppMessage, OrganizationMessage } from "@vtuanjsorg/api-client";
import { Form, Input, Modal, Select } from "antd";
import { useTranslations } from "next-intl";
import { useCallback, useMemo } from "react";

import { testIds } from "@/testIds";

import type { OrgFormValues } from "../_logic/useOrganizations";

interface OrganizationFormModalProps {
  open: boolean;
  /** When set, the modal edits an existing org; otherwise it creates one. */
  organization: OrganizationMessage | null;
  confirmLoading: boolean;
  availableApps: AppMessage[];
  onCancel: () => void;
  onSubmit: (values: OrgFormValues) => void | Promise<void>;
}

/**
 * OrganizationFormModal renders the create/edit org form. In edit mode the
 * `code` and admin fields are hidden because UpdateOrganization does not accept
 * them.
 */
export function OrganizationFormModal({
  open,
  organization,
  confirmLoading,
  availableApps,
  onCancel,
  onSubmit,
}: OrganizationFormModalProps) {
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");
  const [form] = Form.useForm<OrgFormValues>();
  const isEdit = Boolean(organization);

  const appOptions = useMemo(
    () => availableApps.map((a) => ({ value: a.id, label: a.id })),
    [availableApps],
  );

  const handleAfterOpenChange = useCallback(
    (visible: boolean) => {
      if (!visible) return;
      if (organization) {
        form.setFieldsValue({
          code: organization.code,
          name: organization.name,
          logoUrl: organization.logoUrl,
          address: organization.address,
          metadata: organization.metadata,
          apps: organization.apps ?? [],
          adminEmail: "",
          adminFirstName: "",
          adminLastName: "",
        });
      } else {
        form.resetFields();
      }
    },
    [organization, form],
  );

  const handleOk = async () => {
    const values = await form.validateFields();
    await onSubmit(values);
  };

  return (
    <Modal
      open={open}
      title={isEdit ? tOrg("EditOrganization") : tOrg("CreateOrganization")}
      okText={isEdit ? t("Save") : t("Create")}
      cancelText={t("Cancel")}
      confirmLoading={confirmLoading}
      onOk={handleOk}
      onCancel={onCancel}
      afterOpenChange={handleAfterOpenChange}
      destroyOnHidden
      maskClosable={false}
      data-testid={testIds.orgForm}
    >
      <Form form={form} layout="vertical" preserve={false}>
        {!isEdit && (
          <Form.Item
            name="code"
            label={t("Code")}
            rules={[{ required: true, message: tOrg("CodeRequired") }]}
          >
            <Input placeholder={t("Code")} data-testid={testIds.orgFieldCode} />
          </Form.Item>
        )}
        <Form.Item
          name="name"
          label={t("Name")}
          rules={[{ required: true, message: tOrg("NameRequired") }]}
        >
          <Input placeholder={t("Name")} data-testid={testIds.orgFieldName} />
        </Form.Item>
        <Form.Item name="logoUrl" label={tOrg("LogoUrl")}>
          <Input placeholder={tOrg("LogoUrl")} />
        </Form.Item>
        <Form.Item name="address" label={tOrg("Address")}>
          <Input placeholder={tOrg("Address")} />
        </Form.Item>
        <Form.Item name="metadata" label={tOrg("Metadata")}>
          <Input.TextArea rows={2} placeholder={tOrg("MetadataHint")} />
        </Form.Item>
        <Form.Item name="apps" label={tOrg("Apps")}>
          <Select
            mode="multiple"
            placeholder={tOrg("AppsHint")}
            options={appOptions}
          />
        </Form.Item>
        {!isEdit && (
          <>
            <Form.Item
              name="adminEmail"
              label={tOrg("AdminEmail")}
              rules={[
                { required: true, message: tOrg("AdminEmailRequired") },
                { type: "email", message: tOrg("AdminEmailInvalid") },
              ]}
            >
              <Input placeholder={tOrg("AdminEmail")} />
            </Form.Item>
            <Form.Item name="adminFirstName" label={tOrg("AdminFirstName")}>
              <Input placeholder={tOrg("AdminFirstName")} />
            </Form.Item>
            <Form.Item name="adminLastName" label={tOrg("AdminLastName")}>
              <Input placeholder={tOrg("AdminLastName")} />
            </Form.Item>
          </>
        )}
      </Form>
    </Modal>
  );
}
