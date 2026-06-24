"use client";

import { Card, Typography } from "antd";
import type { CardProps } from "antd";
import type { ReactNode } from "react";

import styles from "./styles.module.scss";

export interface PageCardProps extends Omit<CardProps, "title" | "extra"> {
  /** Heading rendered top-left of the card. */
  title?: ReactNode;
  /** Action area rendered top-right (e.g. a "Create" button). */
  action?: ReactNode;
  children?: ReactNode;
  "data-testid"?: string;
}

/**
 * PageCard is the standard container for a list/detail page: an Ant Design Card
 * with a consistent title + right-aligned action header. Pass `action` instead
 * of wiring `title`/`extra` by hand so every page reads the same.
 */
export function PageCard({ title, action, children, "data-testid": testId, ...cardProps }: PageCardProps) {
  const header =
    title === undefined && action === undefined ? undefined : (
      <div className={styles.titleRow}>
        <Typography.Title level={4} className={styles.title}>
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
