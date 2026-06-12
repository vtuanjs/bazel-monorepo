"use client";

import { ReloadOutlined, SearchOutlined } from "@ant-design/icons";
import { Button, Form, Space } from "antd";
import { useTranslations } from "next-intl";
import type { ReactNode } from "react";

interface FilterFormProps {
  onFinish: () => void;
  onReset: () => void;
  onReload?: () => void;
  children: ReactNode;
}

export function FilterForm({ onFinish, onReset, onReload, children }: FilterFormProps) {
  const t = useTranslations("Common");

  return (
    <Form
      layout="inline"
      style={{ marginBottom: 16, rowGap: 8, flexWrap: "wrap" }}
      onFinish={onFinish}
    >
      {children}
      <Form.Item>
        <Space>
          <Button type="primary" htmlType="submit" icon={<SearchOutlined />}>
            {t("Search")}
          </Button>
          <Button onClick={onReset}>{t("Cancel")}</Button>
          {onReload ? <Button icon={<ReloadOutlined />} onClick={onReload} /> : null}
        </Space>
      </Form.Item>
    </Form>
  );
}
