"use client";

import { Button, Space } from "antd";
import type { ColumnType } from "antd/es/table";
import { ConfirmButton } from "@vtuanjsorg/ui";
import type { ReactNode } from "react";

interface ActionColumnLabels {
  title: string;
  edit?: string;
  delete?: string;
}

interface ActionColumnConfirm {
  title: string;
  okText: string;
  cancelText: string;
}

interface ActionColumnOptions<T> {
  labels: ActionColumnLabels;
  onEdit?: (record: T) => void;
  onDelete?: (record: T) => void;
  deleteConfirm?: ActionColumnConfirm;
  deleteLoading?: boolean;
  editDisabled?: (record: T) => boolean;
  deleteDisabled?: (record: T) => boolean;
  extra?: (record: T) => ReactNode;
  width?: number;
}

export function buildActionColumn<T>({
  labels,
  onEdit,
  onDelete,
  deleteConfirm,
  deleteLoading,
  editDisabled,
  deleteDisabled,
  extra,
  width = 160,
}: ActionColumnOptions<T>): ColumnType<T> {
  return {
    title: labels.title,
    key: "actions",
    width,
    render: (_, record: T) => (
      <Space size="small" data-testid="action-column">
        {extra?.(record)}
        {onEdit ? (
          <Button
            type="link"
            size="small"
            disabled={editDisabled?.(record) ?? false}
            onClick={() => onEdit(record)}
            data-testid="action-edit"
          >
            {labels.edit}
          </Button>
        ) : null}
        {onDelete && deleteConfirm ? (
          <ConfirmButton
            type="link"
            size="small"
            danger
            disabled={deleteDisabled?.(record) ?? false}
            confirmTitle={deleteConfirm.title}
            okText={deleteConfirm.okText}
            cancelText={deleteConfirm.cancelText}
            popconfirmProps={{ okButtonProps: { danger: true, loading: deleteLoading } }}
            onConfirm={() => onDelete(record)}
            data-testid="action-delete"
          >
            {labels.delete}
          </ConfirmButton>
        ) : null}
      </Space>
    ),
  };
}
