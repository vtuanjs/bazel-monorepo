"use client";

import { Alert, Table } from "antd";
import type { TableProps } from "antd";
import { useTranslations } from "next-intl";

interface TableWithErrorProps<T> extends TableProps<T> {
  error?: { message: string } | null;
}
    
export function TableWithError<T extends object>({ error, scroll, ...tableProps }: TableWithErrorProps<T>) {
  const t = useTranslations("Common");

  return (
    <>
      {error ? (
        <Alert
          type="error"
          showIcon
          message={t("Error")}
          description={error.message}
          style={{ marginBottom: 16 }}
        />
      ) : null}
      <Table<T> scroll={{ x: "max-content", ...scroll }} {...tableProps} />
    </>
  );
}
