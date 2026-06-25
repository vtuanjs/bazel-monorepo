"use client";

// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import { Button, Popconfirm, Space } from "antd";
import type { ColumnType } from "antd/es/table";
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
    fixed: "right",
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
          <Popconfirm
            title={deleteConfirm.title}
            okText={deleteConfirm.okText}
            cancelText={deleteConfirm.cancelText}
            okButtonProps={{ danger: true, loading: deleteLoading ?? false }}
            onConfirm={() => onDelete(record)}
          >
            <Button
              type="link"
              size="small"
              danger
              disabled={deleteDisabled?.(record) ?? false}
              data-testid="action-delete"
            >
              {labels.delete}
            </Button>
          </Popconfirm>
        ) : null}
      </Space>
    ),
  };
}
