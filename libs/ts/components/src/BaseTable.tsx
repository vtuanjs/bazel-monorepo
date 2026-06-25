"use client";

// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import { Alert, Table } from "antd";
import type { TableProps } from "antd";
import { useTranslations } from "next-intl";

interface BaseTableProps<T> extends TableProps<T> {
  error?: { message: string } | null;
  "data-testid"?: string;
}

export function BaseTable<T extends object>({ error, scroll, columns, pagination, "data-testid": testId, ...tableProps }: BaseTableProps<T>) {
  const t = useTranslations("Common");

  const currentPage = typeof pagination === "object" && pagination ? (pagination.current ?? 1) : 1;
  const pageSize = typeof pagination === "object" && pagination ? (pagination.pageSize ?? 10) : 10;

  const rowNoColumn = {
    title: "",
    key: "__rowNo",
    width: 56,
    render: (_: unknown, __: unknown, index: number) => (currentPage - 1) * pageSize + index + 1,
  };

  const columnsWithRowNo = columns ? [rowNoColumn, ...columns] : [rowNoColumn];

  return (
    <>
      {error ? (
        <Alert
          type="error"
          showIcon
          message={t("Error")}
          description={error.message}
          style={{ marginBottom: 16 }}
          data-testid={testId ? `${testId}-error` : "table-error"}
        />
      ) : null}
      <Table<T> scroll={{ x: "max-content", ...scroll }} columns={columnsWithRowNo} {...(pagination !== undefined ? { pagination } : {})} data-testid={testId} {...tableProps} />
    </>
  );
}
