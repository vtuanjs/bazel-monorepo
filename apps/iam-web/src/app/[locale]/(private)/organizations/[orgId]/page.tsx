"use client";

import { ArrowLeftOutlined } from "@ant-design/icons";
import {
  Alert,
  Button,
  Card,
  Flex,
  Skeleton,
  Space,
  Tabs,
  Typography,
} from "antd";
import { useTranslations } from "next-intl";
import { use } from "react";

import { usePageMeta } from "@/hooks";
import { Link } from "@/navigation";
import { testIds } from "@/testIds";

import { useOrganizationDetail } from "../_logic/useOrganizationDetail";
import { OrgDetailTab } from "../_ui/OrgDetailTab";
import { OrgMembersTab } from "../_ui/OrgMembersTab";
import { OrgRolesTab } from "../_ui/OrgRolesTab";

interface OrganizationDetailPageProps {
  params: Promise<{ orgId: string }>;
}

export default function OrganizationDetailPage({
  params,
}: OrganizationDetailPageProps) {
  const { orgId } = use(params);
  const t = useTranslations("Common");
  const tOrg = useTranslations("Organizations");

  const { organization, isLoading, error, updateOrg, isUpdating, availableApps } =
    useOrganizationDetail(orgId);

  usePageMeta("organizations", [
    { title: tOrg("Title"), href: "/organizations" },
    { title: organization?.name ?? organization?.code ?? orgId },
  ]);

  const items = organization
    ? [
        {
          key: "detail",
          label: tOrg("DetailTab"),
          children: (
            <OrgDetailTab
              organization={organization}
              isUpdating={isUpdating}
              availableApps={availableApps}
              onSave={updateOrg}
            />
          ),
        },
        {
          key: "members",
          label: tOrg("MembersTab"),
          children: <OrgMembersTab orgId={orgId} />,
        },
        {
          key: "roles",
          label: tOrg("RolesTab"),
          children: <OrgRolesTab orgId={orgId} />,
        },
      ]
    : [];

  return (
    <Card data-testid={testIds.orgDetailPage}>
      <Flex justify="space-between" align="center" style={{ marginBottom: 16 }}>
        <Space>
          <Link href="/organizations">
            <Button data-testid={testIds.orgDetailBackBtn} icon={<ArrowLeftOutlined />}>{t("Back")}</Button>
          </Link>
          <Typography.Title level={3} style={{ margin: 0 }}>
            {organization?.name ?? tOrg("Title")}
          </Typography.Title>
        </Space>
      </Flex>

      {error ? (
        <Alert
          type="error"
          showIcon
          message={t("Error")}
          description={error.message}
        />
      ) : isLoading || !organization ? (
        <Skeleton active paragraph={{ rows: 6 }} />
      ) : (
        <Tabs defaultActiveKey="detail" items={items} />
      )}
    </Card>
  );
}
