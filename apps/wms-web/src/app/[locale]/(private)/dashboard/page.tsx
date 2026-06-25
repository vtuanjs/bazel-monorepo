"use client";

import {
  DownloadOutlined,
  InboxOutlined,
  ScheduleOutlined,
  UploadOutlined,
} from "@ant-design/icons";
import { StatusTag } from "@vtuanjsorg/ui";
import { Card, Col, Descriptions, Row, Statistic, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { usePageMeta } from "@/hooks";
import { useCommon } from "@/lib/context";
import {
  inboundOrders,
  inventories,
  outboundOrders,
  putAwayNotes,
  statusTone,
} from "@/lib/mock";

interface ActivityRow {
  id: string;
  code: string;
  kind: string;
  status: string;
}

const recentActivity: ActivityRow[] = [
  ...inboundOrders.slice(0, 3).map((o) => ({ id: o.id, code: o.code, kind: "Inbound", status: o.status })),
  ...outboundOrders.slice(0, 3).map((o) => ({ id: o.id, code: o.code, kind: "Outbound", status: o.status })),
];

export default function DashboardPage() {
  const t = useTranslations("Wms");
  const tNav = useTranslations("Nav");
  const { currentUser } = useCommon();
  const user = currentUser?.user;
  const org = currentUser?.org;
  const roles = currentUser?.orgRoles ?? [];

  usePageMeta("dashboard", [{ title: tNav("Dashboard") }]);

  const itemsInStock = inventories.reduce((sum, row) => sum + row.quantity, 0);
  const pendingPutAway = putAwayNotes.filter((p) => p.status !== "COMPLETED").length;

  const activityColumns: ColumnsType<ActivityRow> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Type", dataIndex: "kind", key: "kind" },
    { title: "Status", dataIndex: "status", key: "status", render: (v: string) => <StatusTag tone={statusTone(v)}>{v}</StatusTag> },
  ];

  return (
    <div data-testid="dashboard-page">
      <Typography.Title level={3}>
        {t("Welcome", { name: user?.name || user?.email || "" })}
      </Typography.Title>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t("TotalInbound")} value={inboundOrders.length} prefix={<DownloadOutlined />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t("TotalOutbound")} value={outboundOrders.length} prefix={<UploadOutlined />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t("ItemsInStock")} value={itemsInStock} prefix={<InboxOutlined />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title={t("PendingPutAway")} value={pendingPutAway} prefix={<ScheduleOutlined />} />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={10}>
          <Card title={t("CurrentSession")}>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label={t("Name")}>{user?.name || "-"}</Descriptions.Item>
              <Descriptions.Item label={t("Email")}>{user?.email || "-"}</Descriptions.Item>
              <Descriptions.Item label={t("Organization")}>{org?.name || "-"}</Descriptions.Item>
              <Descriptions.Item label={t("Roles")}>
                {roles.length > 0
                  ? roles.map((role) => <Tag key={role.id}>{role.name}</Tag>)
                  : "-"}
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
        <Col xs={24} lg={14}>
          <Card title="Recent activity">
            <Table<ActivityRow>
              rowKey="id"
              size="small"
              columns={activityColumns}
              dataSource={recentActivity}
              pagination={false}
              data-testid="dashboard-activity"
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
