"use client";

// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import { Card, Typography } from "antd";
import type { CardProps } from "antd";
import type { CSSProperties, ReactNode } from "react";

export interface PageCardProps extends Omit<CardProps, "title" | "extra"> {
  /** Heading rendered top-left of the card. */
  title?: ReactNode;
  /** Action area rendered top-right (e.g. a "Create" button). */
  action?: ReactNode;
  children?: ReactNode;
  "data-testid"?: string;
}

const titleRowStyle: CSSProperties = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: "var(--space-md)",
};

/**
 * PageCard is the standard container for a list/detail page: an Ant Design Card
 * with a consistent title + right-aligned action header.
 */
export function PageCard({ title, action, children, "data-testid": testId, ...cardProps }: PageCardProps) {
  const header =
    title === undefined && action === undefined ? undefined : (
      <div style={titleRowStyle}>
        <Typography.Title level={4} style={{ margin: 0 }}>
          {title}
        </Typography.Title>
        {action}
      </div>
    );

  return (
    <Card title={header} data-testid={testId} {...cardProps}>
      {children}
    </Card>
  );
}
