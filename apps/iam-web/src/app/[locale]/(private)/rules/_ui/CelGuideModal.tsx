"use client";

import * as React from "react";
import { Modal, Space, Table, Typography } from "antd";

import { testIds } from "@/testIds";

const { Title, Text, Paragraph } = Typography;

interface CelGuideModalProps {
  open: boolean;
  onClose: () => void;
}

const mono: React.CSSProperties = {
  fontFamily: "monospace",
  fontSize: 13,
  background: "var(--color-bg-subtle, #f5f5f5)",
  border: "1px solid var(--color-border, #d9d9d9)",
  borderRadius: 4,
  padding: "2px 6px",
};

function Code({ children }: { children: string }) {
  return <code style={mono}>{children}</code>;
}

const conditionRows = [
  { expr: "cart.total > 100", note: "Numeric comparison" },
  { expr: 'user.tier == "premium"', note: "String equality" },
  { expr: 'cart.total > 50 && user.country == "VN"', note: "AND" },
  { expr: 'user.role in ["admin", "manager"]', note: "List membership" },
  { expr: "has(cart.coupon)", note: "Field existence" },
  { expr: "!user.blocked", note: "Negation" },
];

const outputRows = [
  { expr: "0", note: "Fixed number" },
  { expr: '"free"', note: "Fixed string" },
  { expr: "cart.total * 0.1", note: "10 % of total" },
  { expr: 'user.tier == "gold" ? 0 : 15', note: "Ternary" },
  { expr: '{"fee": cart.total * 0.05}', note: "Object" },
];

const operatorRows = [
  { op: "== !=", desc: "Equality / inequality" },
  { op: "< <= > >=", desc: "Numeric comparison" },
  { op: "&& || !", desc: "Logical AND / OR / NOT" },
  { op: "+ - * / %", desc: "Arithmetic" },
  { op: "x in list", desc: "List membership" },
  { op: "cond ? a : b", desc: "Ternary / conditional" },
  { op: "has(field)", desc: "Field existence check" },
  { op: "size(x)", desc: "Length of string or list" },
  { op: 'x.matches("regex")', desc: "Regular expression match" },
];

const exprColumns = [
  {
    title: "Expression",
    dataIndex: "expr",
    render: (v: string) => <Code>{v}</Code>,
  },
  { title: "Notes", dataIndex: "note" },
];

const opColumns = [
  {
    title: "Operator / function",
    dataIndex: "op",
    render: (v: string) => <Code>{v}</Code>,
  },
  { title: "Description", dataIndex: "desc" },
];

export function CelGuideModal({ open, onClose }: CelGuideModalProps) {
  return (
    <Modal
      open={open}
      onCancel={onClose}
      onOk={onClose}
      title="CEL Expression Guide"
      width={640}
      cancelButtonProps={{ style: { display: "none" } }}
      okText="Got it"
      data-testid={testIds.celGuideModal}
    >
      <Space direction="vertical" style={{ width: "100%" }} size="large">
        <div>
          <Paragraph style={{ marginBottom: 0 }}>
            <Text>
              CEL (Common Expression Language) is a simple expression language
              for writing conditions and outputs. Variables in expressions come
              from the <Text code>Facts (JSON)</Text> object you supply during
              evaluation — each top-level key becomes a variable.
            </Text>
          </Paragraph>
          <Paragraph style={{ marginTop: 8, marginBottom: 0 }}>
            <Text type="secondary">
              Example: facts <Text code>{"{ cart: { total: 120 } }"}</Text> →
              variable <Text code>cart.total</Text> equals{" "}
              <Text code>120</Text>.
            </Text>
          </Paragraph>
        </div>

        <div>
          <Title level={5} style={{ marginBottom: 8 }}>
            Condition (CEL) — must evaluate to boolean
          </Title>
          <Table
            dataSource={conditionRows}
            columns={exprColumns}
            rowKey="expr"
            size="small"
            pagination={false}
            bordered
          />
        </div>

        <div>
          <Title level={5} style={{ marginBottom: 8 }}>
            Output (CEL) — returns any value
          </Title>
          <Table
            dataSource={outputRows}
            columns={exprColumns}
            rowKey="expr"
            size="small"
            pagination={false}
            bordered
          />
        </div>

        <div>
          <Title level={5} style={{ marginBottom: 8 }}>
            Operators &amp; functions
          </Title>
          <Table
            dataSource={operatorRows}
            columns={opColumns}
            rowKey="op"
            size="small"
            pagination={false}
            bordered
          />
        </div>
      </Space>
    </Modal>
  );
}
