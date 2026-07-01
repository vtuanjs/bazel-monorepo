"use client";

import { PlusOutlined } from "@ant-design/icons";
import { Search } from "@vtuanjsorg/ui";
import { Button } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";
import type { ReactNode } from "react";

import {
  BaseTable,
  buildActionColumn,
  EntityFormModal,
  PageCard,
} from "@vtuanjsorg/components";
import type { MockRecord } from "@/lib/mock/store";
import type { EntityCrud } from "@/lib/mock/useEntityCrud";

interface EntityListPageProps<T extends MockRecord> {
  testId: string;
  title: ReactNode;
  /** Singular entity name used for the create button + modal titles. */
  entityName: string;
  /** Display columns (without the row-number or action columns). */
  columns: ColumnsType<T>;
  crud: EntityCrud<T>;
  searchPlaceholder?: string;
  /** When false, hides the create button + modal (read-only list). */
  editable?: boolean;
  rowKey?: string;
}

/**
 * EntityListPage is the shared list-page shell: title + create button, a
 * debounced search, a paginated table with edit/delete row actions, and the
 * create/edit modal. It is fully driven by the <EntityCrud> bundle so each
 * feature page stays declarative.
 */
export function EntityListPage<T extends MockRecord>({
  testId,
  title,
  entityName,
  columns,
  crud,
  searchPlaceholder,
  editable = true,
  rowKey = "id",
}: EntityListPageProps<T>) {
  const t = useTranslations("Common");

  const actionColumn = buildActionColumn<T>({
    labels: { title: t("Actions"), edit: t("Edit"), delete: t("Delete") },
    onEdit: crud.modal.openEdit,
    onDelete: (record) => crud.remove(record.id),
    deleteConfirm: {
      title: t("DeleteConfirm"),
      okText: t("Delete"),
      cancelText: t("Cancel"),
    },
  });

  const tableColumns = editable ? [...columns, actionColumn] : columns;

  return (
    <>
      <PageCard
        data-testid={testId}
        title={title}
        action={
          editable ? (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={crud.modal.openCreate}
              data-testid={`${testId}-create`}
            >
              {t("Create", { name: entityName })}
            </Button>
          ) : undefined
        }
      >
        <div style={{ marginBottom: 16, maxWidth: 360 }}>
          <Search
            placeholder={searchPlaceholder ?? t("SearchPlaceholder")}
            onSearch={crud.onSearch}
            data-testid={`${testId}-search`}
          />
        </div>

        <BaseTable<T>
          rowKey={rowKey}
          columns={tableColumns}
          dataSource={crud.records}
          data-testid={`${testId}-table`}
          pagination={{
            current: crud.page,
            pageSize: crud.pageSize,
            total: crud.total,
            onChange: crud.onPaginationChange,
            showSizeChanger: true,
            showTotal: (count) => `${count}`,
          }}
        />
      </PageCard>

      {editable ? (
        <EntityFormModal
          open={crud.modal.open}
          title={
            crud.modal.isEdit
              ? t("EditTitle", { name: entityName })
              : t("Create", { name: entityName })
          }
          form={crud.modal.form}
          fields={crud.fields}
          onOk={crud.modal.handleOk}
          onCancel={crud.modal.close}
          afterOpenChange={crud.modal.afterOpenChange}
          okText={t("Save")}
          cancelText={t("Cancel")}
          data-testid={`${testId}-modal`}
        />
      ) : null}
    </>
  );
}
