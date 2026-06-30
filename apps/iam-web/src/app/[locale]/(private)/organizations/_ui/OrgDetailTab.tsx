"use client";

import type { AppMessage, OrganizationMessage } from "@vtuanjsorg/api-client";
import { Button, Descriptions, Form, Input, Select, Space, Tag } from "antd";
import { useTranslations } from "next-intl";
import { useEffect, useMemo, useState } from "react";

import { testIds } from "@/testIds";
import { formatTimestamp } from "@/utils/format";
import type { OrgDetailFormValues } from "../_logic/useOrganizationDetail";

interface OrgDetailTabProps {
  organization: OrganizationMessage;
  isUpdating: boolean;
  availableApps: AppMessage[];
  onSave: (values: OrgDetailFormValues) => void | Promise<void>;
}

/**
 * OrgDetailTab shows the organization's read-only facts plus an editable form
 * for the mutable fields (name, logo, address, metadata).
 */
export function OrgDetailTab({
  organization,
  isUpdating,
  availableApps,
  onSave,
}: OrgDetailTabProps) {
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");
  const [form] = Form.useForm<OrgDetailFormValues>();
  const [editing, setEditing] = useState(false);

  const appOptions = useMemo(
    () => availableApps.map((a) => ({ value: a.id, label: a.id })),
    [availableApps],
  );

  useEffect(() => {
    form.setFieldsValue({
      name: organization.name,
      logoUrl: organization.logoUrl,
      address: organization.address,
      metadata: organization.metadata,
      apps: organization.apps ?? [],
    });
  }, [organization, form]);

  const handleSave = async () => {
    const values = await form.validateFields();
    await onSave(values);
    setEditing(false);
  };

  const handleCancel = () => {
    form.setFieldsValue({
      name: organization.name,
      logoUrl: organization.logoUrl,
      address: organization.address,
      metadata: organization.metadata,
      apps: organization.apps ?? [],
    });
    setEditing(false);
  };

  return (
    <div data-testid={testIds.orgDetailTab}>
      <Descriptions
        bordered
        column={1}
        size="small"
        style={{ marginBottom: 24 }}
      >
        <Descriptions.Item label="ID">{organization.id}</Descriptions.Item>
        <Descriptions.Item label={t("Code")}>
          {organization.code}
        </Descriptions.Item>
        <Descriptions.Item label={t("Status")}>
          {organization.locked ? (
            <Tag color="red">{tOrg("Locked")}</Tag>
          ) : (
            <Tag color="green">{t("Active")}</Tag>
          )}
        </Descriptions.Item>
        <Descriptions.Item label={tOrg("OwnerId")}>
          {organization.ownerId || "-"}
        </Descriptions.Item>
        <Descriptions.Item label={tOrg("Apps")}>
          {organization.apps?.length
            ? organization.apps.map((id) => <Tag key={id}>{id}</Tag>)
            : "-"}
        </Descriptions.Item>
        <Descriptions.Item label={tOrg("CreatedAt")}>
          {formatTimestamp(organization.createdAt)}
        </Descriptions.Item>
        <Descriptions.Item label={tOrg("UpdatedAt")}>
          {formatTimestamp(organization.updatedAt)}
        </Descriptions.Item>
      </Descriptions>

      <Form
        form={form}
        layout="vertical"
        disabled={!editing}
        style={{ maxWidth: 560 }}
        data-testid={testIds.orgDetailForm}
      >
        <Form.Item
          name="name"
          label={t("Name")}
          rules={[{ required: true, message: tOrg("NameRequired") }]}
        >
          <Input placeholder={t("Name")} />
        </Form.Item>
        <Form.Item name="logoUrl" label={tOrg("LogoUrl")}>
          <Input placeholder={tOrg("LogoUrl")} />
        </Form.Item>
        <Form.Item name="address" label={tOrg("Address")}>
          <Input placeholder={tOrg("Address")} />
        </Form.Item>
        <Form.Item name="metadata" label={tOrg("Metadata")}>
          <Input.TextArea rows={3} placeholder={tOrg("MetadataHint")} />
        </Form.Item>
        <Form.Item name="apps" label={tOrg("Apps")}>
          <Select
            mode="multiple"
            placeholder={tOrg("AppsHint")}
            options={appOptions}
          />
        </Form.Item>
      </Form>

      <Space>
        {editing ? (
          <>
            <Button data-testid={testIds.orgDetailSaveBtn} type="primary" loading={isUpdating} onClick={handleSave}>
              {t("Save")}
            </Button>
            <Button data-testid={testIds.orgDetailCancelBtn} onClick={handleCancel} disabled={isUpdating}>
              {t("Cancel")}
            </Button>
          </>
        ) : (
          <Button data-testid={testIds.orgDetailEditBtn} type="primary" onClick={() => setEditing(true)}>
            {t("Edit")}
          </Button>
        )}
      </Space>
    </div>
  );
}
