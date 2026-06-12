"use client";

import { Button, Popconfirm } from "antd";
import type { ButtonProps, PopconfirmProps } from "antd";
// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import type { ReactNode } from "react";

export interface ConfirmButtonProps extends Omit<ButtonProps, "onClick"> {
  /** Confirmation title shown in the Popconfirm bubble. */
  confirmTitle: ReactNode;
  /** Optional secondary line under the title. */
  confirmDescription?: ReactNode;
  okText?: ReactNode;
  cancelText?: ReactNode;
  /** Marks the confirm action (and button) as destructive. */
  danger?: boolean;
  onConfirm: () => void;
  /** Extra props forwarded to the underlying Popconfirm. */
  popconfirmProps?: Partial<PopconfirmProps>;
}

/**
 * ConfirmButton is an Ant Design Button gated behind a Popconfirm — the
 * activate/block/delete pattern repeated across every list page.
 */
export function ConfirmButton({
  confirmTitle,
  confirmDescription,
  okText,
  cancelText,
  danger = false,
  onConfirm,
  popconfirmProps,
  children,
  ...buttonProps
}: ConfirmButtonProps) {
  return (
    <Popconfirm
      title={confirmTitle}
      description={confirmDescription}
      okText={okText}
      cancelText={cancelText}
      onConfirm={onConfirm}
      {...(danger ? { okButtonProps: { danger: true } } : {})}
      {...popconfirmProps}
    >
      <Button danger={danger} {...buttonProps}>
        {children}
      </Button>
    </Popconfirm>
  );
}
