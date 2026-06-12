"use client";

import { Result } from "antd";
import type { ResultProps } from "antd";
// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import type { FC, ReactNode } from "react";

// antd types Result as a compound `ResultType`; pin it to its FC signature so
// it is a valid JSX component under every tsconfig (incl. the Bazel build,
// where a duplicate @types/react drops the call signature).
const ResultView = Result as unknown as FC<ResultProps>;

export interface ErrorResultProps {
  /** Any thrown value with a `message`, e.g. a ConnectError or Error. */
  error?: { message?: string } | null;
  title?: ReactNode;
  /** Overrides the error message as the sub-title when provided. */
  subTitle?: ReactNode;
  extra?: ReactNode;
}

/**
 * ErrorResult renders a full-section error state from a thrown value — the
 * `<Result status="error" …>` block repeated across list pages.
 */
export function ErrorResult({ error, title, subTitle, extra }: ErrorResultProps) {
  return (
    <ResultView
      status="error"
      title={title ?? "Something went wrong"}
      subTitle={subTitle ?? error?.message}
      extra={extra}
    />
  );
}
