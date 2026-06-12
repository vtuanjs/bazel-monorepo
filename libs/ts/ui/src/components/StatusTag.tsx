"use client";

import { Tag } from "antd";
// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import type { ReactNode } from "react";

/** Semantic status tones mapped to Ant Design Tag preset colors. */
export type StatusTone =
  | "success"
  | "error"
  | "warning"
  | "processing"
  | "default";

const TONE_COLOR: Record<StatusTone, string> = {
  success: "green",
  error: "red",
  warning: "orange",
  processing: "blue",
  default: "default",
};

export interface StatusTagProps {
  tone: StatusTone;
  children: ReactNode;
}

/**
 * StatusTag renders a status label with a consistent color per tone, so every
 * list/table across the app reads the same (active = green, locked = red, …).
 */
export function StatusTag({ tone, children }: StatusTagProps) {
  return <Tag color={TONE_COLOR[tone]}>{children}</Tag>;
}
